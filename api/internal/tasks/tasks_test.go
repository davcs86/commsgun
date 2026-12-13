package tasks_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/app"

	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/enqueue"
	"github.com/davcs86/commsgun/api/internal/listeners"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/service"
	"github.com/davcs86/commsgun/api/internal/service/servicetest"
	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/internal/tasks"
	"github.com/davcs86/commsgun/api/internal/worker"
)

const (
	appKey     = "app-key-0123456789abcdef0123456789abcdef"
	sender     = "Alerts <alerts-unique@sender.example>"
	subject    = "subject-unique-7731"
	textBody   = "text-body-unique-5519"
	rcptA      = "alice-unique@rcpt.example"
	rcptB      = "bob-unique@rcpt.example"
	failedText = "provider-said-unique-9042"
)

var emailFake = worker.InstanceKey{Channel: model.ChannelEmail, ID: "fake"}

func getenv(k string) string {
	return map[string]string{
		"COMMSGUN_CONFIG": `{"apps":[{"id":"web","channels":{"email":{"per_minute":100,"per_day":1000,` +
			`"senders":["` + sender + `"],"default_sender":"` + sender + `"}}}],` +
			`"providers":{"email":{"name":"fake","per_minute":100,"per_day":1000},"sms":null}}`,
		"SERVICE_KEYS":        `{"web":{"key":"` + appKey + `","class":"app"}}`,
		"COMMSGUN_ALLOW_FAKE": "1",
	}[k]
}

// lockedBuf is a log sink the tasks and the test share.
type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func open(t *testing.T, log *slog.Logger, opts service.Options) *servicetest.Opened {
	t.Helper()
	o, err := servicetest.Open(t.TempDir(), getenv, log, opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { o.Close() })
	return o
}

func waitFor(t *testing.T, d time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out after %v waiting for %s", d, what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestBuildIsWorkerPollerSweeper: Build returns the three legacy loops as tasks and the worker check.
func TestBuildIsWorkerPollerSweeper(t *testing.T) {
	o := open(t, nil, service.Options{})
	ts, checks := tasks.Build(o.Service.Runtime(), o.Deps.Log)
	var names []string
	for _, tk := range ts {
		names = append(names, tk.Name)
	}
	if got := strings.Join(names, ","); got != "worker,poller,sweeper" {
		t.Errorf("tasks %s, want worker,poller,sweeper", got)
	}
	if len(checks) != 1 || checks[0].Name != "worker" {
		t.Errorf("checks %v, want only worker", checks)
	}
}

// TestWorkerCheck fails until the first tick and once the last tick is older than constants.WorkerFresh, as 9200's
// /healthz reports "worker".
func TestWorkerCheck(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
	o := open(t, nil, service.Options{Clock: clk, Providers: map[worker.InstanceKey]provider.Provider{emailFake: provider.NewFake()}})
	rt := o.Service.Runtime()
	_, checks := tasks.Build(rt, o.Deps.Log)
	check := func() error { return checks[0].Func(context.Background()) }
	if check() == nil {
		t.Error("worker check passes before the first tick")
	}
	if err := rt.Worker.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := check(); err != nil {
		t.Errorf("worker check after a tick: %v", err)
	}
	clk.Advance(constants.WorkerFresh)
	if err := check(); err != nil {
		t.Errorf("worker check at exactly %v: %v", constants.WorkerFresh, err)
	}
	clk.Advance(time.Millisecond)
	if check() == nil {
		t.Errorf("worker check passes %v after the last tick", constants.WorkerFresh+time.Millisecond)
	}
}

// TestSweeperSweepsAsItStarts: the first sweep runs when the task starts, not an interval later.
func TestSweeperSweepsAsItStarts(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
	out := &lockedBuf{}
	o := open(t, slog.New(slog.NewJSONHandler(out, nil)), service.Options{Clock: clk,
		Providers: map[worker.InstanceKey]provider.Provider{emailFake: provider.NewFake()}})
	rt := o.Service.Runtime()
	a := rt.Config.Apps["web"]
	body := []byte(`{"channel":"email","to":["` + rcptA + `"],"subject":"` + subject + `","text":"` + textBody + `"}`)
	if _, f := enqueue.Submit(context.Background(), rt.Config, rt.Store, clk.Now(), &a, "k1", body, "127.0.0.1"); f != nil {
		t.Fatalf("submit: %+v", f)
	}
	clk.Advance(constants.MaxSendWindow)
	ts, _ := tasks.Build(rt, o.Deps.Log)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- ts[2].Run(ctx) }()
	waitFor(t, 5*time.Second, "the first sweep to expire the message", func() bool {
		return strings.Contains(out.String(), `"msg":"sweep","expired":1`)
	})
	cancel()
	if err := <-done; err != context.Canceled {
		t.Errorf("sweeper at shutdown = %v, want context.Canceled", err)
	}
}

// proc is serve, through the kit's app.Run, over commsgun's tasks and listeners on loopback ports the kernel picks.
type proc struct {
	o      *servicetest.Opened
	out    *lockedBuf
	enq    string
	cancel context.CancelFunc
	done   chan error
	err    error
}

func start(t *testing.T, p provider.Provider) *proc {
	t.Helper()
	pr := &proc{out: &lockedBuf{}, done: make(chan error, 1)}
	log := slog.New(slog.NewJSONHandler(pr.out, nil))
	pr.o = open(t, log, service.Options{Providers: map[worker.InstanceKey]provider.Provider{emailFake: p}})
	ctx, cancel := context.WithCancel(context.Background())
	pr.cancel = cancel
	spec := app.Spec{Args: []string{"serve"}, Stdout: pr.out, Start: func(context.Context, *slog.Logger) (app.Runtime, error) {
		ts, checks := tasks.Build(pr.o.Service.Runtime(), log)
		d := pr.o.Deps
		d.Checks = append(d.Checks, checks...)
		ls, err := listeners.List(pr.o.Service, d)
		for i := range ls {
			ls[i].Host, ls[i].Port, ls[i].Off = "127.0.0.1", 0, ls[i].Name == "smtp"
		}
		return app.Runtime{Listeners: ls, Tasks: ts}, err
	}}
	go func() { pr.done <- app.Run(ctx, spec) }()
	t.Cleanup(func() { pr.stop(t) })
	waitFor(t, 5*time.Second, "the enqueue listener", func() bool {
		for _, line := range strings.Split(pr.out.String(), "\n") {
			var rec struct{ Msg, Listener, Addr string }
			if json.Unmarshal([]byte(line), &rec) == nil && rec.Msg == "listening" && rec.Listener == "enqueue" {
				pr.enq = rec.Addr
			}
		}
		return pr.enq != ""
	})
	waitFor(t, 5*time.Second, "9200's /healthz", func() bool {
		code, _ := do(t, http.MethodGet, pr.url("/healthz"), nil, "")
		return code == http.StatusOK
	})
	return pr
}

func (p *proc) url(path string) string { return "http://" + p.enq + path }

func (p *proc) stop(t *testing.T) {
	t.Helper()
	p.cancel()
	if p.done == nil {
		return
	}
	select {
	case p.err = <-p.done:
		p.done = nil
	case <-time.After(constants.LeaseDuration):
		t.Fatal("serve did not return after shutdown")
	}
}

func (p *proc) messages(t *testing.T) []model.Message {
	t.Helper()
	now := time.Now()
	items, _, err := p.o.Service.Runtime().Store.ListMessages(context.Background(), store.Filter{From: now.Add(-time.Hour), To: now.Add(time.Hour)}, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

func do(t *testing.T, method, url string, hdr map[string]string, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err.Error()
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func enqueueHeaders(idem string) map[string]string {
	return map[string]string{"X-Commsgun-App": "web", "Authorization": "Bearer " + appKey, "Idempotency-Key": idem,
		"Content-Type": "application/json"}
}

func enqueueBody() string {
	return `{"channel":"email","to":["` + rcptA + `","` + rcptB + `"],"subject":"` + subject + `","text":"` + textBody + `"}`
}

func count(items []model.Message, state model.State) int {
	n := 0
	for _, m := range items {
		if m.State == state {
			n++
		}
	}
	return n
}

// TestEndToEndWithFakeProvider: under serve, a message enqueued on 9200 is sent by the worker task, one per recipient.
func TestEndToEndWithFakeProvider(t *testing.T) {
	p := start(t, provider.NewFake())
	if code, body := do(t, http.MethodPost, p.url("/v1/messages"), enqueueHeaders("k1"), enqueueBody()); code != http.StatusAccepted {
		t.Fatalf("enqueue: %d %s", code, body)
	}
	waitFor(t, 5*time.Second, "both messages sent", func() bool {
		items := p.messages(t)
		return len(items) == 2 && count(items, model.StateSent) == 2
	})
	for _, tc := range []struct {
		name, method, path string
		want               int
	}{
		{"backlog", http.MethodGet, "/healthz/backlog", http.StatusOK},
		{"unknown path", http.MethodGet, "/nope", http.StatusNotFound},
	} {
		if code, body := do(t, tc.method, p.url(tc.path), nil, ""); code != tc.want {
			t.Errorf("%s: got %d (%s), want %d", tc.name, code, body, tc.want)
		} else if tc.want == http.StatusNotFound && !strings.Contains(body, "not_found") {
			t.Errorf("%s: 404 body is not the JSON error: %q", tc.name, body)
		}
	}
	p.stop(t)
	if p.err != nil {
		t.Fatalf("serve returned %v at shutdown", p.err)
	}
}

// TestLogsCarryNoSecretsOrAddresses: the worker's and enqueue's logs under serve hold no key, recipient, sender,
// subject, body or provider text. The admin token, password and session are the kit's, covered by its
// identity/sessionsvc TestNoSecretInLogs and identity/adminsvc TestAuditLinesAndNoSecretsInLogs.
func TestLogsCarryNoSecretsOrAddresses(t *testing.T) {
	fake := provider.NewFake()
	fake.Script(provider.SendResult{Outcome: provider.Permanent, ErrorType: model.ErrProviderRejected, Status: 422,
		ProviderError: failedText, Message: failedText + " " + rcptA})
	p := start(t, fake)
	if code, _ := do(t, http.MethodPost, p.url("/v1/messages"), enqueueHeaders("k1"), enqueueBody()); code != http.StatusAccepted {
		t.Fatalf("enqueue: %d", code)
	}
	bad := enqueueHeaders("k2")
	bad["Authorization"] = "Bearer wrong-" + appKey
	if code, _ := do(t, http.MethodPost, p.url("/v1/messages"), bad, enqueueBody()); code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", code)
	}
	if code, _ := do(t, http.MethodPost, p.url("/v1/messages"), enqueueHeaders("k3"), `{"channel":"email","to":["`+rcptA+`"],"subject":"`+subject+`"}`); code != http.StatusUnprocessableEntity {
		t.Fatalf("want 422, got %d", code)
	}
	waitFor(t, 5*time.Second, "one failed and one sent", func() bool {
		items := p.messages(t)
		return count(items, model.StateFailed) == 1 && count(items, model.StateSent) == 1
	})
	p.stop(t)
	logs := p.out.String()
	if !strings.Contains(logs, "send attempt") {
		t.Fatalf("expected worker log lines, got:\n%s", logs)
	}
	for name, secret := range map[string]string{
		"app key": appKey, "recipient A": rcptA, "recipient B": rcptB, "sender": "alerts-unique@sender.example",
		"subject": subject, "text body": textBody, "provider text": failedText,
	} {
		if strings.Contains(logs, secret) {
			t.Errorf("log contains %s", name)
		}
	}
}

type slowProvider struct {
	provider.Provider
	entered chan struct{}
	once    sync.Once
}

func (s *slowProvider) Send(ctx context.Context, _ model.Message, _ provider.Body) provider.SendResult {
	s.once.Do(func() { close(s.entered) })
	<-ctx.Done()
	return provider.SendResult{Outcome: provider.Retryable, ErrorType: model.ErrTimeout, Message: "interrupted"}
}

// TestGracefulShutdown: shutdown interrupts a send in flight, serve returns nil within a lease, and every message is
// left sent or queued, never sending.
func TestGracefulShutdown(t *testing.T) {
	slow := &slowProvider{Provider: provider.NewFake(), entered: make(chan struct{})}
	p := start(t, slow)
	if code, _ := do(t, http.MethodPost, p.url("/v1/messages"), enqueueHeaders("k1"), enqueueBody()); code != http.StatusAccepted {
		t.Fatalf("enqueue: %d", code)
	}
	select {
	case <-slow.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("send never started")
	}
	begin := time.Now()
	p.stop(t)
	if p.err != nil {
		t.Fatalf("serve returned %v on clean shutdown", p.err)
	}
	if d := time.Since(begin); d > constants.LeaseDuration {
		t.Fatalf("shutdown took %v", d)
	}
	items := p.messages(t)
	if len(items) != 2 {
		t.Fatalf("%d messages, want 2", len(items))
	}
	for _, m := range items {
		if m.State != model.StateSent && m.State != model.StateQueued {
			t.Errorf("message %s in state %s after shutdown, want sent or queued", m.ID, m.State)
		}
	}
}
