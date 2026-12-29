package service_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/acl"
	"github.com/davcs86/homelab-tenant-kit/go/app"
	identityv1 "github.com/davcs86/homelab-tenant-kit/go/gen/tenantkit/identity/v1"
	"github.com/davcs86/homelab-tenant-kit/go/gen/tenantkit/identity/v1/identityv1connect"
	"github.com/davcs86/homelab-tenant-kit/go/identity/local"
	"github.com/davcs86/homelab-tenant-kit/go/identity/sessionsvc"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"
	"github.com/davcs86/homelab-tenant-kit/go/session"
	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"

	aclfiles "github.com/davcs86/commsgun/api/acl"
	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/service"
	"github.com/davcs86/commsgun/api/internal/service/servicetest"
	"github.com/davcs86/commsgun/api/internal/store/migrations"
	apiv1 "github.com/davcs86/commsgun/gen/commsgun/v1"
	apiv1connect "github.com/davcs86/commsgun/gen/commsgun/v1/commsgunv1connect"
)

const internalToken = "test-internal-token-0123456789abcdef"

type env struct {
	db       *kitstore.DB
	rt       *service.Runtime
	clk      *clock.Fake
	sessions identityv1connect.SessionServiceClient
	client   apiv1connect.CommsgunServiceClient
	log      *syncBuffer
}

// syncBuffer collects the service's log lines; the server writes them on its own goroutines.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// now is the services' clock at the start of each test.
var now = time.Date(2026, 11, 13, 12, 0, 30, 0, time.UTC)

const opsSender = "Ops <ops@example.com>"

// testConfig is a COMMSGUN_CONFIG with app1 and, when ops, the probe's app ops (sms too when sms); email goes through
// the fake provider and sms has none, so an sms probe is held.
func testConfig(ops, sms bool) string {
	apps := `{"id":"app1","channels":{"email":{"per_minute":10,"per_day":10,"senders":["s@x.com"],"default_sender":"s@x.com"}}}`
	if ops {
		chs := `"email":{"per_minute":2,"per_day":5,"senders":["` + opsSender + `"],"default_sender":"` + opsSender + `"}`
		if sms {
			chs += `,"sms":{"per_minute":5,"per_day":50}`
		}
		apps += `,{"id":"ops","channels":{` + chs + `}}`
	}
	return `{"apps":[` + apps + `],"providers":{"email":{"name":"fake","per_minute":60,"per_day":100},"sms":null}}`
}

// testKeys is SERVICE_KEYS for testConfig's apps.
func testKeys(ops bool) string {
	keys := `"app1":{"key":"app1-key-0123456789abcdef0123456789abcdef","class":"app"}`
	if ops {
		keys += `,"ops":{"key":"ops-key-0123456789abcdef0123456789abcdef","class":"app"}`
	}
	return "{" + keys + "}"
}

// newEnv is newEnvWith over testConfig(true, true).
func newEnv(t *testing.T) env { return newEnvWith(t, testConfig(true, true), testKeys(true)) }

// newEnvWith serves the service, opened as serve opens it with config and keys, a fake clock at now and the fake
// email provider, and the kit's session service, behind the kit's real chain over a fresh, migrated database.
func newEnvWith(t *testing.T, config, keys string) env {
	t.Helper()
	ctx := context.Background()
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	db, err := kitstore.Open(ctx, kitstore.Config{Driver: "sqlite", DataDir: t.TempDir(), Name: "test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migrations.Run(ctx, db, roles); err != nil {
		t.Fatal(err)
	}
	internal, err := rpc.InternalTokenAuthenticator(internalToken)
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := session.NewManager(db, internal, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	discard := slog.New(slog.NewJSONHandler(io.Discard, nil))
	signIn, err := sessionsvc.New(db, local.NewSource(db), sessions, roles, sessionsvc.AuthModeLocal, discard)
	if err != nil {
		t.Fatal(err)
	}
	methods := maps.Clone(apiv1.Methods)
	maps.Copy(methods, identityv1.Methods)
	chain := rpc.NewHandler(methods, []rpc.Authenticator{internal, sessions}, acl.NewAuthorizer(db, roles), rpc.WithLogger(discard))
	logs := &syncBuffer{}
	log := slog.New(slog.NewJSONHandler(logs, nil))
	serviceKeys, err := rpc.ParseServiceKeys(keys, roles)
	if err != nil {
		t.Fatal(err)
	}
	getenv := func(k string) string {
		return map[string]string{"COMMSGUN_CONFIG": config, "COMMSGUN_ALLOW_FAKE": "1",
			"CREDENTIALS_KEY": strings.Repeat("k", 32)}[k]
	}
	clk := clock.NewFake(now)
	svc := service.New(db, log)
	deps := app.Deps{DB: db, Log: log, Getenv: getenv, ServiceKeys: serviceKeys, Authorizer: acl.NewAuthorizer(db, roles)}
	if err := svc.Open(ctx, deps, service.Options{Clock: clk, Rand: func() float64 { return 0.5 },
		Build: servicetest.Build(provider.NewFake())}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(apiv1connect.NewCommsgunServiceHandler(svc, chain))
	mux.Handle(identityv1connect.NewSessionServiceHandler(signIn, chain))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return env{
		db:       db,
		rt:       svc.Runtime(),
		clk:      clk,
		sessions: identityv1connect.NewSessionServiceClient(srv.Client(), srv.URL),
		client:   apiv1connect.NewCommsgunServiceClient(srv.Client(), srv.URL),
		log:      logs,
	}
}

// signIn creates a user holding roles, signs them in as the UI server does, and returns their session token.
func (e env) signIn(t *testing.T, username string, roles ...string) (userID, token string) {
	t.Helper()
	ctx := context.Background()
	const password = "a test password, long enough"
	id, err := local.Create(ctx, e.db, username, password, roles...)
	if err != nil {
		t.Fatal(err)
	}
	req := connect.NewRequest(&identityv1.SignInRequest{Username: username, Password: password, ClientAddress: "192.0.2.1"})
	req.Header().Set("Authorization", "Bearer "+internalToken)
	res, err := e.sessions.SignIn(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	return id, res.Msg.GetSessionToken()
}

func as[T any](token string, msg *T) *connect.Request[T] {
	req := connect.NewRequest(msg)
	req.Header().Set("Authorization", "Bearer "+internalToken)
	req.Header().Set(rpc.SessionHeader, token)
	return req
}

func TestGetStatusIsPublic(t *testing.T) {
	res, err := newEnv(t).client.GetStatus(context.Background(), connect.NewRequest(&apiv1.GetStatusRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Msg.GetOk() {
		t.Fatal("status is not ok")
	}
}

func TestStoreFailureIsLoggedNotLeaked(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "tester", "admin")
	if _, err := e.db.Writer().Exec(`ALTER TABLE messages RENAME TO messages_gone`); err != nil {
		t.Fatal(err)
	}
	_, err := e.client.ListMessages(context.Background(), as(token, &apiv1.ListMessagesRequest{
		Filter: &apiv1.MessageFilter{Recipient: "a-private-recipient"}}))
	if connect.CodeOf(err) != connect.CodeInternal {
		t.Fatalf("err %v, want internal", err)
	}
	if strings.Contains(err.Error(), "messages") {
		t.Fatalf("the client sees the store error: %v", err)
	}
	logged := e.log.String()
	if !strings.Contains(logged, `"cause":"sqlite_1"`) || strings.Contains(logged, "messages_gone") {
		t.Fatalf("the store error is not logged by its class alone; log:\n%s", logged)
	}
	if strings.Contains(logged, "a-private-recipient") {
		t.Fatalf("the log carries request content:\n%s", logged)
	}
}

func TestUserWithoutRoleIsDenied(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "tester")
	_, err := e.client.GetFacets(context.Background(), as(token, &apiv1.GetFacetsRequest{}))
	if connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("err %v, want permission_denied", err)
	}
}
