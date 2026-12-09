package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/config"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/enqueue"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/internal/worker"
)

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

// An instance id unlike its type name must reach every key; config.Load still derives ID = Name.
func TestInstanceIDDiffersFromTypeName(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	cfg, err := config.Load(envFor(dir, nil))
	if err != nil {
		t.Fatal(err)
	}
	cfg.Providers[model.ChannelEmail] = &config.ProviderCfg{ID: "primary", Name: "fake", PerMinute: 1, PerDay: 100}
	app := cfg.Apps["app1"]
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "commsgun.db")+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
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

	armed := &armedFake{}
	providers, checkers, err := buildProviders(cfg, func(p provider.Provider) provider.Provider {
		armed.Fake = p.(*provider.Fake)
		return armed
	})
	if err != nil {
		t.Fatal(err)
	}
	key := worker.InstanceKey{Channel: model.ChannelEmail, ID: "primary"}
	if len(providers) != 1 || providers[key] == nil || len(checkers) != 1 || checkers[key] == nil {
		t.Fatalf("buildProviders key (main.go): providers %v checkers %v, want only %v",
			slices.Collect(maps.Keys(providers)), slices.Collect(maps.Keys(checkers)), key)
	}
	w, err := worker.New(st, providers, cfg, clk, log, func() float64 { return 0.5 })
	if err != nil {
		t.Fatalf("worker map check (worker.go newWorker): %v", err)
	}

	body := []byte(`{"channel":"email","to":["` + rcptA + `"],"subject":"` + subject + `","text":"` + textBody + `"}`)
	if _, f := enqueue.Submit(ctx, cfg, st, clk.Now(), &app, "k1", body, "127.0.0.1"); f != nil {
		t.Fatalf("submit: %+v", f)
	}
	if got := fmt.Sprint(col(`SELECT provider FROM messages`)); got != "[primary]" {
		t.Fatalf("enqueue (submit.go messages.provider): %s, want [primary]", got)
	}
	out, f := enqueue.Submit(ctx, &config.Config{}, st, clk.Now(), &app, "k2", body, "127.0.0.1")
	if f != nil {
		t.Fatalf("held submit: %+v", f)
	}
	heldID := out.Result.MessageIDs[0]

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
	ov, err := st.Overview(ctx, clk.Now(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if ps := ov.Providers[0]; ps.Channel != "email" || ps.PausedUntil == nil {
		t.Fatalf("Overview pause (query_admin.go Overview provider_pauses): %s paused_until %v, want email paused", ps.Channel, ps.PausedUntil)
	}
	if _, ok, err := st.Backlog(ctx, clk.Now(), cfg.Providers); err != nil || ok {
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
	if ov, err = st.Overview(ctx, clk.Now(), cfg); err != nil {
		t.Fatal(err)
	}
	if used := ov.Providers[0].Minute.Used; used != 1 {
		t.Fatalf("Overview usage (query_admin.go Overview rate_counters): minute used %d, want 1", used)
	}

	clk.Set(t0.Add(12 * time.Minute))
	if oldest, ok, err := st.Backlog(ctx, clk.Now(), cfg.Providers); err != nil || !ok || !oldest.Equal(t0) {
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
	if err := worker.NewPoller(st, checkers, clk, log).Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(col(`SELECT state FROM messages WHERE id=?`, id)); got != "[delivered]" {
		t.Fatalf("poller checker key (main.go buildProviders checkers): state %s, want [delivered]", got)
	}

	for _, idem := range []string{"k3", "k4"} {
		if out, f = enqueue.Submit(ctx, cfg, st, clk.Now(), &app, idem, body, "127.0.0.1"); f != nil {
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
