// tenantkit: generated, do not edit

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/acl"
	"github.com/davcs86/homelab-tenant-kit/go/app"
	identityv1 "github.com/davcs86/homelab-tenant-kit/go/gen/tenantkit/identity/v1"
	"github.com/davcs86/homelab-tenant-kit/go/gen/tenantkit/identity/v1/identityv1connect"
	"github.com/davcs86/homelab-tenant-kit/go/health"
	"github.com/davcs86/homelab-tenant-kit/go/identity"
	"github.com/davcs86/homelab-tenant-kit/go/identity/local"
	"github.com/davcs86/homelab-tenant-kit/go/identity/sessionsvc"
	"github.com/davcs86/homelab-tenant-kit/go/importer"
	"github.com/davcs86/homelab-tenant-kit/go/importer/importertest"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"
	"github.com/davcs86/homelab-tenant-kit/go/store"
	"go.yaml.in/yaml/v3"

	aclfiles "github.com/davcs86/commsgun/api/acl"
	"github.com/davcs86/commsgun/api/internal/legacy"
	"github.com/davcs86/commsgun/api/internal/listeners"
	"github.com/davcs86/commsgun/api/internal/service"
	"github.com/davcs86/commsgun/api/internal/store/migrations"
	apiv1 "github.com/davcs86/commsgun/gen/commsgun/v1"
)

const testInternalToken = "test-internal-token-0123456789abcdef"

// testIssuer stands for the platform's provider; the UI server proves its sign-ins, so nothing fetches it here.
const testIssuer = "https://sso.example.test"

// testServiceKeys is a SERVICE_KEYS serve accepts: empty while roles.yaml declares no service_classes, else a key of
// each class, so the serve tests pass whatever classes the tenant declares.
var testServiceKeys = func() string {
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		return ""
	}
	var entries []string
	for _, class := range slices.Sorted(maps.Keys(roles.ServiceClasses())) {
		entries = append(entries, `"`+class+`": {"key": "test-service-key-0123456789abcdef-`+class+`", "class": "`+class+`"}`)
	}
	if len(entries) == 0 {
		return ""
	}
	return "{" + strings.Join(entries, ", ") + "}"
}()

// testAuditKey is an AUDIT_KEY serve accepts (tenantkit.yaml audit: {usernames: hashed}).
const testAuditKey = "test-audit-key-0123456789abcdef-0123456789"

func openDB(t *testing.T) (*store.DB, acl.RoleSet) {
	t.Helper()
	ctx := context.Background()
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(ctx, store.Config{Driver: "sqlite", DataDir: t.TempDir(), Name: "commsgun"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migrations.Run(ctx, db, roles); err != nil {
		t.Fatal(err)
	}
	return db, roles
}

func newServer(t *testing.T) (*httptest.Server, *store.DB) {
	t.Helper()
	db, roles := openDB(t)
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	h, err := newHandler(db, roles, service.New(db, log), nil, testInternalToken, "both", log, nil,
		sessionsvc.WithOIDC(sessionsvc.OIDC{Issuer: testIssuer, GroupPrefix: groupPrefix}))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv, db
}

func TestHealthz(t *testing.T) {
	srv, _ := newServer(t)
	res, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
}

// healthz returns GET /healthz's status, headers and body.
func healthz(t *testing.T, url string) (int, http.Header, string) {
	t.Helper()
	res, err := http.Get(url + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, res.Header, string(body)
}

// TestHealthzBodyUnchanged: without tenant checks, /healthz answers v1.0.0's bytes in both states.
func TestHealthzBodyUnchanged(t *testing.T) {
	srv, db := newServer(t)
	want := func(wantCode int, wantBody string) {
		t.Helper()
		code, header, body := healthz(t, srv.URL)
		if code != wantCode || body != wantBody || header.Get("Content-Type") != "application/json" || header.Get("Cache-Control") != "no-store" {
			t.Fatalf("status %d, headers %v, body %q; want %d %q", code, header, body, wantCode, wantBody)
		}
	}
	want(http.StatusOK, "{\"status\":\"ok\"}\n")
	_ = db.Close()
	want(http.StatusServiceUnavailable, "{\"failed\":[\"store\"],\"status\":\"failing\"}\n")
}

// TestHealthzJoinsTenantChecks: /healthz runs the store check, then tasks.List's checks, and names each that fails.
func TestHealthzJoinsTenantChecks(t *testing.T) {
	db, roles := openDB(t)
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	checks := []health.Check{
		{Name: "tenant-ok", Func: func(context.Context) error { return nil }},
		{Name: "tenant-down", Func: func(context.Context) error { return errors.New("down") }},
	}
	h, err := newHandler(db, roles, service.New(db, log), checks, testInternalToken, "both", log, nil,
		sessionsvc.WithOIDC(sessionsvc.OIDC{Issuer: testIssuer, GroupPrefix: groupPrefix}))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	if code, _, body := healthz(t, srv.URL); code != http.StatusServiceUnavailable || body != "{\"failed\":[\"tenant-down\"],\"status\":\"failing\"}\n" {
		t.Fatalf("status %d body %q, want 503 naming tenant-down only", code, body)
	}
	_ = db.Close()
	if _, _, body := healthz(t, srv.URL); body != "{\"failed\":[\"store\",\"tenant-down\"],\"status\":\"failing\"}\n" {
		t.Fatalf("body %q, want the store check first, then the tenant's", body)
	}
}

// tenantListenersFor lists what serve would get from listeners.List, with settings from the environment.
func tenantListenersFor(t *testing.T) []app.Listener {
	t.Helper()
	db, _ := openDB(t)
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	got, err := listeners.List(service.New(db, log), app.Deps{DB: db, Log: log, Getenv: os.Getenv})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// TestListenersMatchTenantkitYAML: serve refuses to start unless listeners.List returns tenantkit.yaml's listeners.
func TestListenersMatchTenantkitYAML(t *testing.T) {
	if err := checkListeners(tenantListenersFor(t)); err != nil {
		t.Fatal(err)
	}
}

// TestServeBindsFromTheVariable: each listener tenantkit.yaml's bind names (spec 2026-12-09 §6.1, v1.3) listens on the
// address its variable holds; a host name or another port is refused at start naming the variable, never the value;
// a listener whose entry is when_unset: off does not start while its variable is unset. Settings of the tenant's own
// come from the environment, as for listeners.List above.
func TestServeBindsFromTheVariable(t *testing.T) {
	type bind struct {
		name, env string
		port      int
		off       bool
	}
	binds := []bind{{"api", "ADMIN_ADDR", 9201, false}, {"enqueue", "ENQUEUE_ADDR", 9200, false}, {"smtp", "SMTP_ADDR", 9203, true}}
	settings := func(t *testing.T) map[string]string {
		env := map[string]string{"AUDIT_KEY": testAuditKey, "SERVICE_KEYS": testServiceKeys, "INTERNAL_API_TOKEN": testInternalToken, "OIDC_ISSUER": testIssuer}
		env["DATA_DIR"] = t.TempDir()
		for _, b := range binds {
			env[b.env] = ""
		}
		return env
	}
	serve := func(ctx context.Context, env map[string]string, stdout io.Writer) error {
		return run(ctx, []string{"serve"}, func(k string) string {
			if v := ldapEnv(k); v != "" {
				return v
			}
			if v, ok := env[k]; ok {
				return v
			}
			return os.Getenv(k)
		}, nil, stdout, io.Discard)
	}
	// Bounded: were a refusal missing, serve would run.
	refusing, stop := context.WithTimeout(context.Background(), 30*time.Second)
	defer stop()
	for _, b := range binds {
		for _, value := range []string{"commsgun.example.test", fmt.Sprintf("127.0.0.1:%d", b.port+1)} {
			env := settings(t)
			env[b.env] = value
			err := serve(refusing, env, io.Discard)
			if want := fmt.Sprintf("config: %s must be an IP address, optionally with :%d", b.env, b.port); err == nil || err.Error() != want {
				t.Errorf("%s set to a host name or another port: err %v; want %q", b.env, err, want)
			}
		}
	}

	env := settings(t)
	for _, b := range binds {
		if !b.off {
			env[b.env] = fmt.Sprintf("127.0.0.1:%d", b.port)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var logs strings.Builder
	done := make(chan error, 1)
	go func() { done <- serve(ctx, env, &logs) }()
	accepts := func(port int) bool {
		c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
		if err == nil {
			_ = c.Close()
		}
		return err == nil
	}
	for _, b := range binds {
		for !b.off && !accepts(b.port) {
			select {
			case err := <-done:
				t.Fatalf("serve returned before %s listened: %v", b.name, err)
			case <-ctx.Done():
				t.Fatalf("%s did not listen on 127.0.0.1:%d within 30 s", b.name, b.port)
			case <-time.After(50 * time.Millisecond):
			}
		}
		if b.off && accepts(b.port) {
			t.Errorf("%s is off while %s is unset, but port %d accepts", b.name, b.env, b.port)
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("serve: %v", err)
	}
	for _, b := range binds {
		var want string
		switch {
		case b.off:
			want = `"msg":"listener off: ` + b.name + `"`
		case b.name == "api":
			want = fmt.Sprintf(`"msg":"listening","addr":"127.0.0.1:%d"}`, b.port)
		default:
			want = fmt.Sprintf(`"msg":"listening","addr":"127.0.0.1:%d","listener":"%s"}`, b.port, b.name)
		}
		if strings.Count(logs.String(), want) != 1 {
			t.Errorf("the logs do not say %s once:\n%s", want, logs.String())
		}
	}
}

// TestListenersThatDifferFromTenantkitYAMLAreRefused: start-up names each missing, extra, repeated or re-ported one.
func TestListenersThatDifferFromTenantkitYAMLAreRefused(t *testing.T) {
	var listed []app.Listener
	for _, name := range slices.Sorted(maps.Keys(tenantListeners)) {
		listed = append(listed, app.Listener{Name: name, Port: tenantListeners[name], Handler: http.NotFoundHandler()})
	}
	refused := func(got []app.Listener, names ...string) {
		t.Helper()
		err := checkListeners(got)
		if err == nil {
			t.Fatalf("%v accepted", got)
		}
		for _, n := range names {
			if !strings.Contains(err.Error(), n) {
				t.Errorf("err %v does not name %s", err, n)
			}
		}
	}
	extra := app.Listener{Name: "not-in-tenantkit-yaml", Port: 65000, Handler: http.NotFoundHandler()}
	refused(append(slices.Clone(listed), extra), "listener not-in-tenantkit-yaml", "65000")
	refused(append(slices.Clone(listed), extra, extra), "returns it twice")
	for i, l := range listed {
		refused(slices.Delete(slices.Clone(listed), i, i+1), "listener "+l.Name, "does not return it")
		moved := slices.Clone(listed)
		moved[i].Port++
		refused(moved, "listener "+l.Name, fmt.Sprintf("port %d", l.Port+1), fmt.Sprintf("port %d", l.Port))
	}
}

func TestEveryNonPublicMethodRefusesAnonymousCallers(t *testing.T) {
	srv, _ := newServer(t)
	methods := maps.Clone(apiv1.Methods)
	maps.Copy(methods, identityv1.Methods)
	for procedure, rule := range methods {
		if rule.Public {
			continue
		}
		res, err := http.Post(srv.URL+procedure, "application/json", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", procedure, res.StatusCode)
		}
	}
}

// TestEveryMethodRefusesAnOversizedBody (kit v1.4.2): the API reads at most rpc.MaxRequestBytes (1 MiB) of a request.
// A body one byte over is refused with resource_exhausted (HTTP 429) for every method, before any credential is
// read; a body at the cap gets past the cap, to the method's own answer.
func TestEveryMethodRefusesAnOversizedBody(t *testing.T) {
	srv, _ := newServer(t)
	methods := maps.Clone(apiv1.Methods)
	maps.Copy(methods, identityv1.Methods)
	body := func(size int) string {
		const head, tail = `{"padding":"`, `"}`
		return head + strings.Repeat("p", size-len(head)-len(tail)) + tail
	}
	post := func(procedure, body string) (int, string) {
		res, err := http.Post(srv.URL+procedure, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, string(b)
	}
	for procedure := range methods {
		status, answer := post(procedure, body(rpc.MaxRequestBytes+1))
		if status != http.StatusTooManyRequests || !strings.Contains(answer, `"code":"resource_exhausted"`) {
			t.Errorf("%s, one byte over the cap: status %d, %.200s; want 429 resource_exhausted", procedure, status, answer)
		}
		if status, answer = post(procedure, body(rpc.MaxRequestBytes)); strings.Contains(answer, "resource_exhausted") {
			t.Errorf("%s, at the cap: status %d, %.200s", procedure, status, answer)
		}
	}
}

// TestSignInGivesASessionForTheAPI signs in with a role that lists users if roles.yaml has one, else with the first
// role it gives other than by a grant, and then lists users only when that role may.
func TestSignInGivesASessionForTheAPI(t *testing.T) {
	srv, db := newServer(t)
	ctx := context.Background()
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	perms := roles.Roles()
	names := slices.Sorted(maps.Keys(perms))
	i := slices.IndexFunc(names, func(r string) bool {
		return !roles.IsGrantOnly(r) && slices.Contains(perms[r], identityv1.PermTenantkitUsersRead)
	})
	lists := i >= 0
	if !lists {
		i = slices.IndexFunc(names, func(r string) bool { return !roles.IsGrantOnly(r) })
	}
	if i < 0 {
		t.Fatal("roles.yaml gives no role other than by a grant")
	}
	role := names[i]
	const password = "a test password, long enough"
	if _, err := local.Create(ctx, db, "tester", password, role); err != nil {
		t.Fatal(err)
	}
	signIn := connect.NewRequest(&identityv1.SignInRequest{Username: "tester", Password: password, ClientAddress: "192.0.2.1"})
	signIn.Header().Set("Authorization", "Bearer "+testInternalToken)
	res, err := identityv1connect.NewSessionServiceClient(srv.Client(), srv.URL).SignIn(ctx, signIn)
	if err != nil {
		t.Fatal(err)
	}
	who := connect.NewRequest(&identityv1.WhoAmIRequest{})
	who.Header().Set("Authorization", "Bearer "+testInternalToken)
	who.Header().Set(rpc.SessionHeader, res.Msg.GetSessionToken())
	me, err := identityv1connect.NewSessionServiceClient(srv.Client(), srv.URL).WhoAmI(ctx, who)
	if err != nil {
		t.Fatalf("a guarded method refused the session: %v", err)
	}
	if u := me.Msg.GetUser().GetUsername(); u != "tester" {
		t.Fatalf("the session is %q's, want tester's", u)
	}
	t.Run("ListUsers", func(t *testing.T) {
		if !lists {
			t.Skip("roles.yaml gives no role tenantkit_users:read")
		}
		users := connect.NewRequest(&identityv1.ListUsersRequest{Limit: 10})
		users.Header().Set("Authorization", "Bearer "+testInternalToken)
		users.Header().Set(rpc.SessionHeader, res.Msg.GetSessionToken())
		got, err := identityv1connect.NewAdminServiceClient(srv.Client(), srv.URL).ListUsers(ctx, users)
		if err != nil {
			t.Fatalf("the %s role cannot list users: %v", role, err)
		}
		if u := got.Msg.GetUsers(); len(u) != 1 || u[0].GetUsername() != "tester" {
			t.Fatalf("ListUsers = %v", u)
		}
	})
}

// ssoSignIn asks CreateOIDCSession, as the UI server does once the provider has proved the person.
func ssoSignIn(t *testing.T, srv *httptest.Server, subject, username string, groups ...string) (*identityv1.CreateOIDCSessionResponse, error) {
	t.Helper()
	req := connect.NewRequest(&identityv1.CreateOIDCSessionRequest{Issuer: testIssuer, Subject: subject, Username: username, Groups: groups})
	req.Header().Set("Authorization", "Bearer "+testInternalToken)
	res, err := identityv1connect.NewSessionServiceClient(srv.Client(), srv.URL).CreateOIDCSession(context.Background(), req)
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// TestFirstLoginCreatesUserWithRoleFromGroup: a first sign-in through the provider creates the user with the role
// its group commsgun-<role> names; another tenant's group grants nothing.
func TestFirstLoginCreatesUserWithRoleFromGroup(t *testing.T) {
	srv, _ := newServer(t)
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var role string
	for name, perms := range roles.Roles() {
		if slices.Contains(perms, identityv1.PermTenantkitUsersRead) {
			role = name
		}
	}
	if role == "" {
		t.Skip("roles.yaml gives no role tenantkit_users:read")
	}
	res, err := ssoSignIn(t, srv, "subject-1", "tester", "other-tenant-"+role, groupPrefix+role)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.GetUser().GetRoles(); !slices.Equal(got, []string{role}) {
		t.Fatalf("roles %v, want [%s]", got, role)
	}
	users := connect.NewRequest(&identityv1.ListUsersRequest{Limit: 10})
	users.Header().Set("Authorization", "Bearer "+testInternalToken)
	users.Header().Set(rpc.SessionHeader, res.GetSessionToken())
	got, err := identityv1connect.NewAdminServiceClient(srv.Client(), srv.URL).ListUsers(context.Background(), users)
	if err != nil {
		t.Fatalf("the %s role cannot list users: %v", role, err)
	}
	if u := got.Msg.GetUsers(); len(u) != 1 || u[0].GetUsername() != "tester" {
		t.Fatalf("ListUsers = %v", u)
	}
}

// TestNoRoleGroupIsRefusedAndCreatesNothing: a person in none of this tenant's role groups gets no account.
func TestNoRoleGroupIsRefusedAndCreatesNothing(t *testing.T) {
	srv, db := newServer(t)
	_, err := ssoSignIn(t, srv, "subject-2", "nobody", "other-tenant-admin", "commsgun")
	if connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("err %v, want permission denied", err)
	}
	var n int
	if err := db.Reader().QueryRow(`SELECT count(*) FROM users`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d users, %v; want none", n, err)
	}
}

func TestAdminCreatesNoPasswordWithoutPasswordSignIn(t *testing.T) {
	getenv := func(k string) string {
		return map[string]string{"DATA_DIR": t.TempDir(), "AUTH_MODE": "oidc"}[k]
	}
	err := run(context.Background(), []string{"admin", "create", "tester", "--role", "admin"}, getenv,
		strings.NewReader("a test password, long enough\n"), io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "password sign-in is off") {
		t.Fatalf("err %v, want a refusal naming why", err)
	}
}

func TestServeNeedsOIDCIssuerUnlessLocal(t *testing.T) {
	getenv := func(k string) string {
		if v := ldapEnv(k); v != "" {
			return v
		}
		return map[string]string{"DATA_DIR": t.TempDir(),
			"AUDIT_KEY": testAuditKey, "SERVICE_KEYS": testServiceKeys, "INTERNAL_API_TOKEN": testInternalToken, "AUTH_MODE": "oidc"}[k]
	}
	err := run(context.Background(), []string{"serve"}, getenv, nil, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "OIDC_ISSUER") {
		t.Fatalf("err %v, want one naming OIDC_ISSUER", err)
	}
}

func TestMigrateCreatesNoUser(t *testing.T) {
	db, _ := openDB(t)
	var n int
	if err := db.Reader().QueryRow(`SELECT count(*) FROM users`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("%d users after migrate, want 0", n)
	}
}

func TestRolesTablesEqualRolesYAML(t *testing.T) {
	db, _ := openDB(t)
	b, err := aclfiles.FS.ReadFile("roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Roles map[string]yaml.Node `yaml:"roles"`
	}
	if err := yaml.Unmarshal(b, &file); err != nil {
		t.Fatal(err)
	}
	var want []string
	for role, node := range file.Roles {
		// A role is its permissions, or a mapping that holds them beside its description.
		var entry struct {
			Permissions []string `yaml:"permissions"`
		}
		into := any(&entry.Permissions)
		if node.Kind == yaml.MappingNode {
			into = &entry
		}
		if err := node.Decode(into); err != nil {
			t.Fatal(err)
		}
		for _, p := range entry.Permissions {
			want = append(want, role+" "+p)
		}
	}
	rows, err := db.Reader().Query(`SELECT role || ' ' || permission FROM role_permissions`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		got = append(got, s)
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("role_permissions %v, roles.yaml %v", got, want)
	}
}

// TestServeRefusesWhenAHeldRoleIsRenamed: a role the database holds that roles.yaml neither keeps nor retires refuses
// serve, admin and migrate before any change, naming the role and never the user who holds it.
func TestServeRefusesWhenAHeldRoleIsRenamed(t *testing.T) {
	// Bounded: were the refusal missing, serve would run.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	sc := store.Config{Driver: "sqlite", DataDir: t.TempDir(), Name: "commsgun"}
	env := map[string]string{"DATA_DIR": sc.DataDir}
	maps.Copy(env, map[string]string{"AUDIT_KEY": testAuditKey, "SERVICE_KEYS": testServiceKeys, "INTERNAL_API_TOKEN": testInternalToken, "OIDC_ISSUER": testIssuer})
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(ctx, sc)
	if err != nil {
		t.Fatal(err)
	}
	if err := migrations.Run(ctx, db, roles); err != nil {
		t.Fatal(err)
	}
	// What an earlier roles.yaml left: its role "former", held by a user.
	const userID, username = "user-id-not-for-logs", "username-not-for-logs"
	for _, q := range []string{`INSERT INTO roles (name) VALUES ('former')`,
		`INSERT INTO users (id, username, created_at) VALUES ('` + userID + `', '` + username + `', 0)`,
		`INSERT INTO assignments (user_id, role) VALUES ('` + userID + `', 'former')`} {
		if _, err := db.Writer().ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	_ = db.Close()
	getenv := func(k string) string {
		if v := ldapEnv(k); v != "" {
			return v
		}
		return env[k]
	}
	for _, args := range [][]string{{"serve"}, {"admin", "list"}, {"migrate"}} {
		err := run(ctx, args, getenv, strings.NewReader(""), io.Discard, io.Discard)
		if !errors.Is(err, acl.ErrRoleInUse) || !strings.Contains(err.Error(), `"former" (grants 0, assignments 1, directory_roles 0)`) ||
			strings.Contains(err.Error(), userID) || strings.Contains(err.Error(), username) {
			t.Fatalf("%v: err %v, want ErrRoleInUse naming former and its counts, and no user", args, err)
		}
	}
	db, err = store.Open(ctx, sc)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.Reader().QueryRowContext(ctx, `SELECT count(*) FROM assignments WHERE role = 'former'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("%d assignments of former, %v; want the refused start to change nothing", n, err)
	}
}

func TestServeRefusesAShortInternalToken(t *testing.T) {
	getenv := func(k string) string {
		if v := ldapEnv(k); v != "" {
			return v
		}
		return map[string]string{"DATA_DIR": t.TempDir(), "AUDIT_KEY": testAuditKey, "SERVICE_KEYS": testServiceKeys, "INTERNAL_API_TOKEN": "short",
			"OIDC_ISSUER": testIssuer}[k]
	}
	err := run(context.Background(), []string{"serve"}, getenv, nil, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "INTERNAL_API_TOKEN") || strings.Contains(err.Error(), "short") {
		t.Fatalf("err %v: want a refusal naming INTERNAL_API_TOKEN that does not echo the token", err)
	}
}

// TestServeRefusesServiceKeysWithoutClasses: SERVICE_KEYS (spec 2026-12-09 §6.7, OQ-8) is refused while roles.yaml
// declares no service_classes, and required once it does; the refusal names the variable, never a key.
func TestServeRefusesServiceKeysWithoutClasses(t *testing.T) {
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	const key = "service-key-never-echoed-0123456789abcdef"
	keys, want := `{"relay": {"key": "`+key+`", "class": "app"}}`, "SERVICE_KEYS is set, but roles.yaml declares no service_classes"
	if roles.HasServiceClasses() {
		keys, want = "", "SERVICE_KEYS is required: roles.yaml declares service_classes"
	}
	getenv := func(k string) string {
		if v := ldapEnv(k); v != "" {
			return v
		}
		return map[string]string{"DATA_DIR": t.TempDir(), "INTERNAL_API_TOKEN": testInternalToken,
			"AUDIT_KEY": testAuditKey, "SERVICE_KEYS": keys, "OIDC_ISSUER": testIssuer}[k]
	}
	// A serve that does not refuse runs until the context ends, and then the test fails.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = run(ctx, []string{"serve"}, getenv, nil, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), key) {
		t.Fatalf("err %v: want a refusal containing %q that holds no key", err, want)
	}
}

// TestConnectRefusesServiceKey: a service key is for the tenant's own listeners (spec 2026-12-09 §6.7). On the Connect
// listener every method answers a call bearing one Unauthenticated, as a bearer token and as Basic name:key, since
// its authenticators are the internal token's and the sessions'.
func TestConnectRefusesServiceKey(t *testing.T) {
	srv, _ := newServer(t)
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	const name, key = "relay-test", "service-key-for-a-tenant-listener-0123456789"
	// With service_classes, the key is a real one, which a tenant listener's ServiceKeys accept.
	if classes := slices.Sorted(maps.Keys(roles.ServiceClasses())); len(classes) > 0 {
		keys, err := rpc.ParseServiceKeys(`{"`+name+`": {"key": "`+key+`", "class": "`+classes[0]+`"}}`, roles)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := keys.Authenticate(name, key); !ok {
			t.Fatalf("the key of class %s does not authenticate on a tenant listener", classes[0])
		}
	}
	methods := maps.Clone(apiv1.Methods)
	maps.Copy(methods, identityv1.Methods)
	for procedure := range methods {
		for _, auth := range []string{"Bearer " + key, "Basic " + base64.StdEncoding.EncodeToString([]byte(name+":"+key))} {
			req, err := http.NewRequest(http.MethodPost, srv.URL+procedure, strings.NewReader("{}"))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", auth)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			if res.StatusCode != http.StatusUnauthorized || !strings.Contains(string(body), `"code":"unauthenticated"`) {
				t.Errorf("%s with %s: status %d %s, want 401 unauthenticated", procedure, strings.Fields(auth)[0], res.StatusCode, body)
			}
		}
	}
}

// TestServeRefusesShortAuditKey: with tenantkit.yaml's audit: {usernames: hashed} (spec 2026-12-09 §6.7), serve requires
// AUDIT_KEY, at least 32 characters, and refuses it before the store opens, naming the variable, never the key.
func TestServeRefusesShortAuditKey(t *testing.T) {
	const short = "short-audit-key-never-echoed"
	for key, want := range map[string]string{"": "AUDIT_KEY", short: "AUDIT_KEY must be at least 32 characters"} {
		getenv := func(k string) string {
			if v := ldapEnv(k); v != "" {
				return v
			}
			return map[string]string{"DATA_DIR": t.TempDir(), "AUDIT_KEY": key, "SERVICE_KEYS": testServiceKeys,
				"INTERNAL_API_TOKEN": testInternalToken, "OIDC_ISSUER": testIssuer}[k]
		}
		// A serve that does not refuse runs until the context ends, and then the test fails.
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := run(ctx, []string{"serve"}, getenv, nil, io.Discard, io.Discard)
		cancel()
		if err == nil || !strings.Contains(err.Error(), want) || (key != "" && strings.Contains(err.Error(), key)) {
			t.Fatalf("AUDIT_KEY of %d characters: err %v, want a refusal containing %q that holds no key", len(key), err, want)
		}
	}
}

// ldapEnv holds directory settings start-up accepts; nothing connects to the directory in these tests.
func ldapEnv(k string) string {
	return map[string]string{"LDAP_URL": "ldap://localhost:3890", "LDAP_BASE_DN": "dc=example,dc=test",
		"LDAP_BIND_DN": "uid=svc,ou=people,dc=example,dc=test", "LDAP_BIND_PASSWORD": "a-test-bind-password"}[k]
}

// TestServeRefusesADirectoryOutsideTheTransportRule: plain ldap to a host that is not loopback, ldaps without the CA
// file, or no directory at all is refused at start-up, naming the setting and never the bind password.
func TestServeRefusesADirectoryOutsideTheTransportRule(t *testing.T) {
	for name, c := range map[string]struct{ url, names string }{
		"plain ldap to another host": {"ldap://directory.example.test:3890", "LDAP_URL"},
		"ldaps without its CA file":  {"ldaps://directory.example.test:6360", "LDAP_CA_FILE"},
		"no directory":               {"", "LDAP_URL"},
	} {
		t.Run(name, func(t *testing.T) {
			getenv := func(k string) string {
				if k == "LDAP_URL" {
					return c.url
				}
				if v := ldapEnv(k); v != "" {
					return v
				}
				return map[string]string{"DATA_DIR": t.TempDir(),
					"AUDIT_KEY": testAuditKey, "SERVICE_KEYS": testServiceKeys, "INTERNAL_API_TOKEN": testInternalToken, "OIDC_ISSUER": testIssuer}[k]
			}
			err := run(context.Background(), []string{"serve"}, getenv, nil, io.Discard, io.Discard)
			if err == nil || !strings.Contains(err.Error(), c.names) || strings.Contains(err.Error(), ldapEnv("LDAP_BIND_PASSWORD")) {
				t.Fatalf("err %v, want a refusal naming %s without the bind password", err, c.names)
			}
		})
	}
}

// TestServeBuildsTheDirectoryUnderOIDC: with tenantkit.yaml's directory, serve reads and checks the directory's settings
// under AUTH_MODE oidc too (spec 2026-12-09 §6.8), where password sign-in reads none: no directory, or one outside the
// transport rule, is refused at start-up, naming the setting and never the bind password.
func TestServeBuildsTheDirectoryUnderOIDC(t *testing.T) {
	for name, url := range map[string]string{"no directory": "", "plain ldap to another host": "ldap://directory.example.test:3890"} {
		t.Run(name, func(t *testing.T) {
			getenv := func(k string) string {
				if k == "LDAP_URL" {
					return url
				}
				if v := ldapEnv(k); v != "" {
					return v
				}
				return map[string]string{"DATA_DIR": t.TempDir(), "AUDIT_KEY": testAuditKey, "SERVICE_KEYS": testServiceKeys,
					"INTERNAL_API_TOKEN": testInternalToken, "OIDC_ISSUER": testIssuer, "AUTH_MODE": "oidc"}[k]
			}
			err := run(context.Background(), []string{"serve"}, getenv, nil, io.Discard, io.Discard)
			if err == nil || !strings.Contains(err.Error(), "LDAP_URL") || strings.Contains(err.Error(), ldapEnv("LDAP_BIND_PASSWORD")) {
				t.Fatalf("err %v, want a refusal naming LDAP_URL without the bind password", err)
			}
		})
	}
}

// TestAdminRefusesDirectoryVerbsWithoutTheDirectory: the admin CLI started without the directory's settings (a
// network-less admin service) refuses the verbs that need the directory, pointing to the running API container (spec
// 2026-12-09 §6.8); with them, it runs them, and the verbs that need no directory run either way.
func TestAdminRefusesDirectoryVerbsWithoutTheDirectory(t *testing.T) {
	dataDir := t.TempDir()
	admin := func(withDirectory bool, args ...string) (string, error) {
		var out bytes.Buffer
		err := run(context.Background(), append([]string{"admin"}, args...), func(k string) string {
			if v := ldapEnv(k); v != "" && withDirectory {
				return v
			}
			return map[string]string{"DATA_DIR": dataDir}[k]
		}, nil, &out, io.Discard)
		return out.String(), err
	}
	for _, args := range [][]string{{"recheck"}, {"held-pass", "list"}, {"pending-cleanup", "list"}} {
		_, err := admin(false, args...)
		want := "admin: needs the directory: run it in the running API container: docker compose exec commsgun-api /commsgun-api admin " + args[0]
		if err == nil || err.Error() != want {
			t.Errorf("%v without the directory: err %v, want %q", args, err, want)
		}
	}
	if _, err := admin(false, "list"); err != nil {
		t.Fatalf("list without the directory: %v", err)
	}
	// The process's own log lines follow the verb's output on stdout.
	if out, err := admin(true, "pending-cleanup", "list"); err != nil || !strings.HasPrefix(out, "pending cleanups: 0 (held 0)\n") {
		t.Fatalf("pending-cleanup list with the directory: %q, %v", out, err)
	}
}

func TestUnsetExternalAccountsTakesTheDefault(t *testing.T) {
	getenv := func(k string) string { return map[string]string{"DATA_DIR": t.TempDir()}[k] }
	if err := run(context.Background(), []string{"migrate"}, getenv, nil, io.Discard, io.Discard); err != nil {
		t.Fatalf("without EXTERNAL_ACCOUNTS: %v", err)
	}
}

func TestUnknownExternalAccountsIsRefused(t *testing.T) {
	getenv := func(k string) string {
		return map[string]string{"DATA_DIR": t.TempDir(), "EXTERNAL_ACCOUNTS": "everyone"}[k]
	}
	err := run(context.Background(), []string{"migrate"}, getenv, nil, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "EXTERNAL_ACCOUNTS") || strings.Contains(err.Error(), "everyone") {
		t.Fatalf("err %v, want one naming EXTERNAL_ACCOUNTS without the value", err)
	}
	if _, err := identity.ParseExternalAccounts("existing"); err != nil {
		t.Fatalf("tenantkit.yaml's external_accounts: %v", err)
	}
}

func TestUnknownAuthModeIsRefused(t *testing.T) {
	getenv := func(k string) string { return map[string]string{"DATA_DIR": t.TempDir(), "AUTH_MODE": "nobody"}[k] }
	err := run(context.Background(), []string{"migrate"}, getenv, nil, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "AUTH_MODE") {
		t.Fatalf("err %v, want one naming AUTH_MODE", err)
	}
}

// dataDirState lists dir's entries with each one's size and modification time.
func dataDirState(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "%s %d %s\n", e.Name(), info.Size(), info.ModTime())
	}
	return b.String()
}

// TestServeRefusesLegacyData: a database the kit did not write, under the kit's name or IMPORT_FILE's, refuses every
// start before the store opens; the refusal names the file, never what it holds, and nothing in DATA_DIR changes.
func TestServeRefusesLegacyData(t *testing.T) {
	for name, file := range map[string]string{"under the kit's name": "commsgun.db", "named IMPORT_FILE": "legacy.db"} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			data := t.TempDir()
			legacy, err := store.Open(ctx, store.Config{Driver: "sqlite", DSN: filepath.Join(data, file)})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := legacy.Writer().Exec(`CREATE TABLE legacy_rows (body TEXT); INSERT INTO legacy_rows VALUES ('not for logs')`); err != nil {
				t.Fatal(err)
			}
			_ = legacy.Close()
			before := dataDirState(t, data)
			// A short token: without the refusal, serve would stop at it rather than serve.
			getenv := func(k string) string {
				return map[string]string{"DATA_DIR": data, "IMPORT_FILE": "legacy.db", "AUDIT_KEY": testAuditKey, "SERVICE_KEYS": testServiceKeys, "INTERNAL_API_TOKEN": "short"}[k]
			}
			for _, args := range [][]string{{"serve"}, {"admin", "list"}, {"migrate"}, {"migrate", "--import-status"}} {
				err := run(ctx, args, getenv, strings.NewReader(""), io.Discard, io.Discard)
				if !errors.Is(err, importer.ErrLegacyData) || !strings.Contains(err.Error(), filepath.Join(data, file)) ||
					strings.Contains(err.Error(), "legacy_rows") || strings.Contains(err.Error(), "not for logs") {
					t.Fatalf("%v: err %v, want ErrLegacyData naming %s and nothing it holds", args, err, file)
				}
			}
			if after := dataDirState(t, data); after != before {
				t.Fatalf("DATA_DIR holds\n%swas\n%s", after, before)
			}
		})
	}
}

// TestServeRefusesWhileTheImportLockIsHeld: serve takes the import lock before the store opens, and refuses at once
// while another process holds it.
func TestServeRefusesWhileTheImportLockIsHeld(t *testing.T) {
	data := t.TempDir()
	lock, err := importer.TakeLock(data)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Release()
	getenv := func(k string) string {
		if v := ldapEnv(k); v != "" {
			return v
		}
		// A short token: without the lock, serve would stop at it rather than serve.
		return map[string]string{"DATA_DIR": data, "AUDIT_KEY": testAuditKey, "SERVICE_KEYS": testServiceKeys, "INTERNAL_API_TOKEN": "short", "OIDC_ISSUER": testIssuer}[k]
	}
	err = run(context.Background(), []string{"serve"}, getenv, nil, io.Discard, io.Discard)
	if !errors.Is(err, importer.ErrLocked) {
		t.Fatalf("err %v, want ErrLocked", err)
	}
	if _, err := os.Stat(filepath.Join(data, "commsgun.db")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the store was opened under another holder's lock: %v", err)
	}
}

// TestImportStatusNeedsOnlyDataDir: migrate --import-status, given DATA_DIR alone, prints whether the import marker is
// present and creates or changes nothing, whether or not the database exists.
func TestImportStatusNeedsOnlyDataDir(t *testing.T) {
	ctx := context.Background()
	data := t.TempDir()
	getenv := func(k string) string { return map[string]string{"DATA_DIR": data}[k] }
	status := func(want string) {
		t.Helper()
		before := dataDirState(t, data)
		var out strings.Builder
		if err := run(ctx, []string{"migrate", "--import-status"}, getenv, nil, &out, io.Discard); err != nil {
			t.Fatal(err)
		}
		if got, _, _ := strings.Cut(out.String(), "\n"); got != want {
			t.Fatalf("printed %q, want %q first", out.String(), want)
		}
		if after := dataDirState(t, data); after != before {
			t.Fatalf("DATA_DIR holds\n%swas\n%s", after, before)
		}
	}
	status("no marker")
	if err := run(ctx, []string{"migrate"}, getenv, nil, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	status("no marker")
	db, err := store.Open(ctx, store.Config{Driver: "sqlite", DataDir: data, Name: "commsgun"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Writer().Exec(`CREATE TABLE tenantkit_import (imported_at TEXT); INSERT INTO tenantkit_import VALUES ('now')`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	status("marker present")
}

// TestNoImportWithoutImportFrom: without IMPORT_FROM, serve, admin and migrate start as v1.0.0 did, creating no import
// table and no scratch directory; migrate's import verbs refuse, naming IMPORT_FROM.
func TestNoImportWithoutImportFrom(t *testing.T) {
	ctx := context.Background()
	data := t.TempDir()
	getenv := func(k string) string {
		if v := ldapEnv(k); v != "" {
			return v
		}
		// A short token: serve stops at it, after the import step.
		return map[string]string{"DATA_DIR": data, "AUDIT_KEY": testAuditKey, "SERVICE_KEYS": testServiceKeys, "INTERNAL_API_TOKEN": "short", "OIDC_ISSUER": testIssuer}[k]
	}
	if err := run(ctx, []string{"serve"}, getenv, nil, io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "INTERNAL_API_TOKEN") {
		t.Fatalf("serve: err %v, want the short token refused", err)
	}
	for _, args := range [][]string{{"admin", "list"}, {"migrate"}} {
		if err := run(ctx, args, getenv, strings.NewReader(""), io.Discard, io.Discard); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	db, err := store.Open(ctx, store.Config{Driver: "sqlite", DataDir: data, Name: "commsgun"})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.Reader().QueryRow(`SELECT count(*) FROM sqlite_schema WHERE name LIKE 'tenantkit_import%'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d import tables, %v; want none", n, err)
	}
	if _, err := os.Lstat(filepath.Join(data, ".tenantkit-import-scratch")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a scratch directory without IMPORT_FROM: %v", err)
	}
	for _, flag := range []string{"--import", "--import-check"} {
		if err := run(ctx, []string{"migrate", flag}, getenv, nil, io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "IMPORT_FROM") {
			t.Fatalf("migrate %s: err %v, want a refusal naming IMPORT_FROM", flag, err)
		}
	}
}

// TestImportCheckDirectoryFlag: migrate --import-check --directory needs the directory's settings, naming LDAP_URL;
// migrate --import without them (the rehearsal, with no network) skips the pre-flight and says so; --directory goes
// with --import-check only (spec 2026-12-09 §7.2, OQ-21).
func TestImportCheckDirectoryFlag(t *testing.T) {
	ctx := context.Background()
	data, from := t.TempDir(), t.TempDir()
	importertest.Legacy(t, filepath.Join(from, "commsgun.db"), 2)
	getenv := func(k string) string { return map[string]string{"DATA_DIR": data, "IMPORT_FROM": from}[k] }
	if err := run(ctx, []string{"migrate", "--import-check", "--directory"}, getenv, nil, io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "LDAP_URL") {
		t.Fatalf("--import-check --directory without the directory's settings: err %v, want a refusal naming LDAP_URL", err)
	}
	for _, args := range [][]string{{"--directory"}, {"--import", "--directory"}} {
		if err := run(ctx, append([]string{"migrate"}, args...), getenv, nil, io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "--directory") {
			t.Fatalf("migrate %v: err %v, want a refusal naming --directory", args, err)
		}
	}
	var out strings.Builder
	err := run(ctx, []string{"migrate", "--import"}, getenv, nil, &out, io.Discard)
	if !strings.HasPrefix(out.String(), "directory pre-flight: skipped, no directory settings (LDAP_URL)\n") {
		t.Fatalf("migrate --import without the directory's settings printed %q (err %v); want the pre-flight skipped", out.String(), err)
	}
}

// TestImportFromAnUnknownSourceRefuses: a file no importer knows refuses, with no_importer from the stub
// (importer.NoSource) or source_unknown from a real importer's Identify; while pending, admin and migrate refuse but
// --import-status answers; serve then answers only /healthz, 503 with the code, on the kit's listeners.
func TestImportFromAnUnknownSourceRefuses(t *testing.T) {
	reason := importer.CodeSourceUnknown
	if _, stub := legacy.New().(importer.NoSource); stub {
		reason = importer.CodeNoImporter
	}
	ctx := context.Background()
	data, from := t.TempDir(), t.TempDir()
	importertest.Legacy(t, filepath.Join(from, "commsgun.db"), 2)
	getenv := func(k string) string { return map[string]string{"DATA_DIR": data, "IMPORT_FROM": from}[k] }
	for _, flag := range []string{"--import-check", "--import"} {
		var r *importer.Refusal
		if err := run(ctx, []string{"migrate", flag}, getenv, nil, io.Discard, io.Discard); !errors.As(err, &r) || r.Code != reason {
			t.Fatalf("migrate %s: err %v, want refusal %s", flag, err, reason)
		}
	}
	for _, args := range [][]string{{"admin", "list"}, {"migrate"}} {
		if err := run(ctx, args, getenv, strings.NewReader(""), io.Discard, io.Discard); !errors.Is(err, importer.ErrPending) {
			t.Fatalf("%v: err %v, want ErrPending", args, err)
		}
	}
	var out strings.Builder
	if err := run(ctx, []string{"migrate", "--import-status"}, getenv, nil, &out, io.Discard); err != nil || !strings.HasPrefix(out.String(), "no marker\n") {
		t.Fatalf("--import-status: printed %q, err %v; want no marker", out.String(), err)
	}

	// The kit's listeners answer the refusal on their bound addresses.
	want := []string{"127.0.0.1:9201"}
	rt := refused(&importer.Refusal{Code: reason}, want[0])
	if len(rt.Listeners) != 0 || len(rt.Tasks) != 0 || len(rt.Servers) != len(want) {
		t.Fatalf("%d servers, %d listeners, %d tasks; want %d servers only", len(rt.Servers), len(rt.Listeners), len(rt.Tasks), len(want))
	}
	for i, s := range rt.Servers {
		srv := httptest.NewServer(s.Handler)
		code, header, body := healthz(t, srv.URL)
		res, err := http.Get(srv.URL + "/")
		srv.Close()
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if s.Addr != want[i] || code != http.StatusServiceUnavailable || body != "{\"status\":\"unavailable\",\"reason\":\""+reason+"\"}\n" ||
			header.Get("Content-Type") != "application/json" || res.StatusCode != http.StatusNotFound {
			t.Fatalf("%s: /healthz %d %v %q, / %d; want %s answering 503 with the code and nothing else", s.Addr, code, header, body, res.StatusCode, want[i])
		}
	}
}
