package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/acl"
	"github.com/davcs86/homelab-tenant-kit/go/app"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"
	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"

	aclfiles "github.com/davcs86/commsgun/api/acl"
	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/config"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/enqueue"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/pool"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/seal"
	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/internal/store/migrations"
	"github.com/davcs86/commsgun/api/internal/worker"
)

// Ported from the legacy api/cmd/commsgun-api (e6fd09d instance_test.go).

const (
	sender   = "Alerts <alerts-unique@sender.example>"
	subject  = "subject-unique-7731"
	textBody = "text-body-unique-5519"
	rcptA    = "alice-unique@rcpt.example"

	credentialsKey = "credentials-key-0123456789abcdef0123"
)

// testEnv is a COMMSGUN_CONFIG with one app, web, on the fake email provider; its key is SERVICE_KEYS', not here.
func testEnv(k string) string {
	return map[string]string{
		"COMMSGUN_CONFIG": `{"apps":[{"id":"web","channels":{"email":{"per_minute":100,"per_day":1000,` +
			`"senders":["` + sender + `"],"default_sender":"` + sender + `"}}}],` +
			`"providers":{"email":{"name":"fake","per_minute":100,"per_day":1000},"sms":null}}`,
		"COMMSGUN_ALLOW_FAKE": "1",
		"CREDENTIALS_KEY":     credentialsKey,
	}[k]
}

// openKitDB is the kit's sqlite store under a temporary directory, migrated as serve migrates it.
func openKitDB(t *testing.T) *kitstore.DB {
	t.Helper()
	ctx := context.Background()
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	db, err := kitstore.Open(ctx, kitstore.Config{Driver: "sqlite", DataDir: t.TempDir(), Name: "commsgun", SecureDelete: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migrations.Run(ctx, db, roles); err != nil {
		t.Fatal(err)
	}
	return db
}

// armedFake cancels the tick's context on its next send, as a shutdown mid-send would,
// and runs advance once after a send, as a clock moving mid-tick would.
type armedFake struct {
	*provider.Fake
	cancel  context.CancelFunc
	advance func()
}

func (a *armedFake) Send(ctx context.Context, m model.Message, b provider.Body) provider.SendResult {
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
		return provider.SendResult{Outcome: provider.Retryable, ErrorType: model.ErrTimeout}
	}
	res := a.Fake.Send(ctx, m, b)
	if a.advance != nil {
		a.advance()
		a.advance = nil
	}
	return res
}

func TestInstanceIDDiffersFromTypeName(t *testing.T) {
	ctx := context.Background()
	cfg, err := config.Load(testEnv)
	if err != nil {
		t.Fatal(err)
	}
	app := cfg.Apps["web"]
	kdb := openKitDB(t)
	st := store.New(kdb)
	db := kdb.Reader()
	col := func(q string, args ...any) []string {
		t.Helper()
		rows, err := db.Query(q, args...)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var v string
			if err := rows.Scan(&v); err != nil {
				t.Fatal(err)
			}
			out = append(out, v)
		}
		return out
	}
	counted := func() string {
		t.Helper()
		return fmt.Sprint(col(`SELECT COALESCE(SUM(count),0) FROM rate_counters WHERE scope='provider:email:primary'`))
	}
	t0 := time.Date(2026, 12, 9, 12, 0, 30, 0, time.UTC)
	clk := clock.NewFake(t0)
	var logs bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logs, nil))

	armed := &armedFake{Fake: provider.NewFake()}
	primary := store.Provider{Channel: model.ChannelEmail, ID: "primary", Type: "fake", Label: "Primary", Enabled: true,
		Limits: model.Limits{PerMinute: 1, PerDay: 100}}
	if err := st.CreateProvider(ctx, t0, primary); err != nil {
		t.Fatal(err)
	}
	enable := func(on bool) {
		t.Helper()
		primary.Enabled = on
		if err := st.UpdateProvider(ctx, clk.Now(), primary); err != nil {
			t.Fatal(err)
		}
	}
	key, err := seal.New(credentialsKey)
	if err != nil {
		t.Fatal(err)
	}
	clients := pool.New(st, key, func(_ model.Channel, id string, _ provider.Spec) provider.Provider {
		if id != "primary" {
			t.Errorf("a client was built for %q", id)
		}
		return armed
	}, log)
	w := worker.New(st, clients, clk, log, func() float64 { return 0.5 })

	body := []byte(`{"channel":"email","to":["` + rcptA + `"],"subject":"` + subject + `","text":"` + textBody + `"}`)
	if _, f := enqueue.Submit(ctx, st, clk.Now(), &app, "k1", body, "127.0.0.1"); f != nil {
		t.Fatalf("submit: %+v", f)
	}
	if got := fmt.Sprint(col(`SELECT provider FROM messages`)); got != "[primary]" {
		t.Fatalf("enqueue (submit.go messages.provider): %s, want [primary]", got)
	}
	enable(false)
	out, f := enqueue.Submit(ctx, st, clk.Now(), &app, "k2", body, "127.0.0.1")
	if f != nil {
		t.Fatalf("held submit: %+v", f)
	}
	heldID := out.Result.MessageIDs[0]
	if !out.Held {
		t.Fatal("submit with no enabled provider not held")
	}
	enable(true)

	tctx, cancel := context.WithCancel(ctx)
	armed.cancel = cancel
	if err := w.Tick(tctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("dispatch (worker.go dispatch id): Tick = %v, want the interrupted send's context.Canceled", err)
	}
	if got := fmt.Sprint(col(`SELECT COALESCE(provider,'NULL') FROM messages ORDER BY 1`)); got != "[primary primary]" {
		t.Fatalf("held release (worker.go Tick ReleaseHeld): messages.provider %s, want [primary primary]", got)
	}
	if got := fmt.Sprint(col(`SELECT DISTINCT scope FROM rate_counters WHERE scope LIKE 'provider:%'`)); got != "[provider:email:primary]" {
		t.Fatalf("dispatch (worker.go dispatch id): rate_counters.scope %s, want [provider:email:primary]", got)
	}
	if got := counted(); got != "[0]" {
		t.Fatalf("shutdown release (worker.go send): provider:email:primary counts %s, want [0]", got)
	}

	armed.Script(provider.SendResult{Outcome: provider.Throttled, PauseFor: 10 * time.Minute, PauseReason: provider.PauseRateLimit})
	if err := w.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(col(`SELECT provider FROM provider_pauses`)); got != "[provider:email:primary]" {
		t.Fatalf("pause (worker.go send PauseProvider): provider_pauses.provider %s, want [provider:email:primary]", got)
	}
	if got := counted(); got != "[0]" {
		t.Fatalf("throttle release (worker.go send ProviderRelease): provider:email:primary counts %s, want [0]", got)
	}
	var logged []string
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var rec struct{ Msg, Provider string }
		if json.Unmarshal([]byte(line), &rec) == nil && rec.Msg == "provider throttled" {
			logged = append(logged, rec.Provider)
		}
	}
	if fmt.Sprint(logged) != "[primary]" {
		t.Fatalf("throttle log (worker.go send provider attr): %v, want [primary]", logged)
	}
	ov, err := st.Overview(ctx, clk.Now())
	if err != nil {
		t.Fatal(err)
	}
	if ps := ov.Providers[0]; ps.Channel != "email" || ps.PausedUntil == nil {
		t.Fatalf("Overview pause (query_admin.go Overview provider_pauses): %s paused_until %v, want email paused", ps.Channel, ps.PausedUntil)
	}
	if _, ok, err := st.Backlog(ctx, clk.Now()); err != nil || ok {
		t.Fatalf("Backlog scope (query.go Backlog providerScope): ok=%v err=%v while paused, want false", ok, err)
	}

	clk.Set(t0.Add(11 * time.Minute))
	if err := w.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	sent := col(`SELECT id FROM messages WHERE state=?`, model.StateSent)
	if len(sent) != 1 {
		t.Fatalf("send after pause: sent %v, want one", sent)
	}
	if ov, err = st.Overview(ctx, clk.Now()); err != nil {
		t.Fatal(err)
	}
	if used := ov.Providers[0].Minute.Used; used != 1 {
		t.Fatalf("Overview usage (query_admin.go Overview rate_counters): minute used %d, want 1", used)
	}

	clk.Set(t0.Add(12 * time.Minute))
	if oldest, ok, err := st.Backlog(ctx, clk.Now()); err != nil || !ok || !oldest.Equal(t0) {
		t.Fatalf("Backlog due (query.go Backlog messages.provider): oldest=%v ok=%v err=%v, want %v true", oldest, ok, err, t0)
	}
	if err := w.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(col(`SELECT provider||':'||state FROM messages WHERE id=?`, heldID)); got != "[primary:sent]" || len(armed.Sent()) != 2 {
		t.Fatalf("held message dispatch (worker.go Tick): %s after %d sends, want [primary:sent] after 2", got, len(armed.Sent()))
	}

	id := sent[0]
	armed.SetStatus("fake-"+id, provider.Delivered)
	clk.Set(t0.Add(13 * time.Minute))
	if err := worker.NewPoller(st, clients, clk, log).Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(col(`SELECT state FROM messages WHERE id=?`, id)); got != "[delivered]" {
		t.Fatalf("poller checker (pool.go Checker): state %s, want [delivered]", got)
	}

	for _, idem := range []string{"k3", "k4"} {
		if out, f = enqueue.Submit(ctx, st, clk.Now(), &app, idem, body, "127.0.0.1"); f != nil {
			t.Fatalf("submit %s: %+v", idem, f)
		}
	}
	lateID := out.Result.MessageIDs[0]
	armed.advance = func() { clk.Set(clk.Now().Add(constants.MaxSendWindow)) }
	if err := w.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	later := clk.Now()
	day := time.Date(later.Year(), later.Month(), later.Day(), 0, 0, 0, 0, time.UTC)
	state := fmt.Sprint(col(`SELECT state FROM messages WHERE id=?`, lateID))
	counts := fmt.Sprint(col(`SELECT COALESCE(SUM(count),0) FROM rate_counters WHERE scope='provider:email:primary' AND window_start>=?`, day.UnixMilli()))
	if state != "[expired]" || counts != "[0]" {
		t.Fatalf("expire release (worker.go dispatch release): %s, provider:email:primary counts %s after the deadline, want [expired] [0]", state, counts)
	}
}

// TestProvidersAreImportedOnce: after the first start the database owns them, so neither a changed configuration nor a
// restart brings back what the dashboard changed or deleted.
func TestProvidersAreImportedOnce(t *testing.T) {
	ctx := context.Background()
	kdb := openKitDB(t)
	conf := func(perDay int, resendKey string) func(string) string {
		return func(k string) string {
			return map[string]string{
				"COMMSGUN_CONFIG": fmt.Sprintf(`{"apps":[{"id":"web","channels":{"email":{"per_minute":1,"per_day":1,"senders":["a@b.co"]}}}],`+
					`"providers":{"email":{"name":"resend","per_minute":60,"per_day":%d},"sms":null}}`, perDay),
				"RESEND_API_KEY":  resendKey,
				"CREDENTIALS_KEY": credentialsKey,
			}[k]
		}
	}
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	keys, err := rpc.ParseServiceKeys(`{"web":{"key":"web-key-0123456789abcdef0123456789abcdef","class":"app"}}`, roles)
	if err != nil {
		t.Fatal(err)
	}
	var built []provider.Spec
	start := func(getenv func(string) string) *Runtime {
		t.Helper()
		built = nil
		log := slog.New(slog.NewJSONHandler(io.Discard, nil))
		s := New(kdb, log)
		if err := s.Open(ctx, app.Deps{DB: kdb, Log: log, Getenv: getenv, ServiceKeys: keys}, Options{
			Build: func(_ model.Channel, _ string, s provider.Spec) provider.Provider {
				built = append(built, s)
				return provider.NewFake()
			}}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Runtime().Pool.Enabled(ctx, model.ChannelEmail); err != nil {
			t.Fatal(err)
		}
		return s.Runtime()
	}
	only := func(rt *Runtime) store.Provider {
		t.Helper()
		ps, err := rt.Store.Providers(ctx)
		if err != nil || len(ps) != 1 {
			t.Fatalf("providers %+v (%v), want one", ps, err)
		}
		return ps[0]
	}

	rt := start(conf(100, "re_first"))
	p := only(rt)
	if p.ID != "resend" || p.Label != "Resend" || !p.Enabled || p.Limits != (model.Limits{PerMinute: 60, PerDay: 100}) {
		t.Fatalf("imported %+v", p)
	}
	if len(built) != 1 || built[0].Credential != "re_first" {
		t.Fatalf("built %+v", built)
	}
	if bytes.Contains(p.Credential, []byte("re_first")) {
		t.Fatal("the token is stored in plain text")
	}

	p.Limits, p.Credential = model.Limits{PerMinute: 5, PerMonth: 500}, nil
	if err := rt.Store.UpdateProvider(ctx, rt.Clock.Now(), p); err != nil {
		t.Fatal(err)
	}
	rt = start(conf(9, "re_second"))
	if p = only(rt); p.Limits != (model.Limits{PerMinute: 5, PerMonth: 500}) || len(built) != 1 || built[0].Credential != "re_first" {
		t.Fatalf("a restart changed the provider: %+v", p)
	}

	if err := rt.Store.DeleteProvider(ctx, rt.Clock.Now(), model.ChannelEmail, "resend"); err != nil {
		t.Fatal(err)
	}
	if ps, err := start(conf(100, "re_first")).Store.Providers(ctx); err != nil || len(ps) != 0 {
		t.Fatalf("a restart brought back %+v (%v)", ps, err)
	}
}
