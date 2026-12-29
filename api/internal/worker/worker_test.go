package worker

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/config"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/enqueue"
	"github.com/davcs86/commsgun/api/internal/health"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/pool"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/seal"
	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/internal/store/storetest"
)

var t0 = time.Date(2026, 11, 13, 12, 0, 30, 0, time.UTC)

const rcpt = "someone@example.org"

func half() float64 { return 0.5 }

type env struct {
	st   *store.Store
	db   *sql.DB
	clk  *clock.Fake
	fake *provider.Fake
	logs *bytes.Buffer
}

// at names a provider; ids repeat across channels.
type at struct {
	ch model.Channel
	id string
}

type clients map[at]provider.Provider

func newEnv(t *testing.T, perMinute, perDay int) *env {
	t.Helper()
	dir := t.TempDir()
	kdb := storetest.DBAt(t, dir)
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "commsgun.db")+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	e := &env{st: store.New(kdb), db: db, clk: clock.NewFake(t0), fake: provider.NewFake(), logs: &bytes.Buffer{}}
	e.add(t, model.ChannelEmail, "fake", model.Limits{PerMinute: perMinute, PerDay: perDay})
	return e
}

func (e *env) add(t *testing.T, ch model.Channel, id string, l model.Limits) {
	t.Helper()
	p := store.Provider{Channel: ch, ID: id, Type: "fake", Label: "L " + id, Limits: l, Enabled: true}
	if err := e.st.CreateProvider(context.Background(), e.clk.Now(), p); err != nil {
		t.Fatal(err)
	}
}

func (e *env) remove(t *testing.T, ch model.Channel, id string) {
	t.Helper()
	if err := e.st.DeleteProvider(context.Background(), e.clk.Now(), ch, id); err != nil {
		t.Fatal(err)
	}
}

func (e *env) pool(c clients) *pool.Pool {
	key, err := seal.New("0123456789abcdef0123456789abcdef")
	if err != nil {
		panic(err)
	}
	return pool.New(e.st, key, func(ch model.Channel, id string, _ provider.Spec) provider.Provider { return c[at{ch, id}] }, e.logger())
}

func (e *env) worker() *Worker {
	return e.workerWith(clients{{model.ChannelEmail, "fake"}: e.fake})
}

func (e *env) workerWith(c clients) *Worker {
	return New(e.st, e.pool(c), e.clk, e.logger(), half)
}

func (e *env) logger() *slog.Logger { return slog.New(slog.NewJSONHandler(e.logs, nil)) }

func (e *env) enqueue(t *testing.T, key string, ttl time.Duration) string {
	t.Helper()
	return e.enqueueVia(t, key, ttl, "fake")
}

func (e *env) enqueueVia(t *testing.T, key string, ttl time.Duration, prov string) string {
	t.Helper()
	res, err := e.st.Enqueue(context.Background(), e.clk.Now(), store.EnqueueInput{
		App: "a", Channel: model.ChannelEmail, IdempotencyKey: key, BodyHash: sha256.Sum256([]byte(key)),
		Recipients: []string{rcpt}, Sender: "S <s@example.com>", Subject: "code 123", Text: "hello",
		ExpiresAt: e.clk.Now().Add(ttl), PerMinute: 100, PerDay: 1000, Provider: prov,
	})
	if err != nil {
		t.Fatal(err)
	}
	return res.MessageIDs[0]
}

func (e *env) tick(t *testing.T, w *Worker) {
	t.Helper()
	if err := w.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func (e *env) count(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (e *env) state(t *testing.T, id string) (state string, attempts int) {
	t.Helper()
	if err := e.db.QueryRow(`SELECT state, attempts FROM messages WHERE id=?`, id).Scan(&state, &attempts); err != nil {
		t.Fatal(err)
	}
	return state, attempts
}

func (e *env) bodiesGone(t *testing.T, id string) bool {
	t.Helper()
	return e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND subject IS NULL AND body_text IS NULL AND body_html IS NULL
		AND reply_to IS NULL AND sms_body IS NULL AND body_bytes=?`, id, len("code 123")+len("hello")) == 1
}

func nextMidnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, time.UTC)
}

func TestBackoff(t *testing.T) {
	for _, c := range []struct {
		n    int
		want time.Duration
	}{{1, 30 * time.Second}, {2, 60 * time.Second}, {7, 1920 * time.Second}, {8, 3600 * time.Second}} {
		if got := Backoff(c.n, half); got != c.want {
			t.Errorf("Backoff(%d) = %v, want %v", c.n, got, c.want)
		}
	}
	if got := Backoff(1, func() float64 { return 0 }); got != 24*time.Second {
		t.Errorf("rnd 0: %v, want 24s", got)
	}
	if got := Backoff(1, func() float64 { return 1 }); got != 36*time.Second {
		t.Errorf("rnd 1: %v, want 36s", got)
	}
	if got := Backoff(8, func() float64 { return 1 }); got != 4320*time.Second {
		t.Errorf("rnd 1 at cap: %v, want 4320s", got)
	}
}

func TestSendSuccess(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Hour)
	w := e.worker()
	e.tick(t, w)
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='sent' AND sent_at=? AND provider_message_id=? AND attempts=1 AND locked_until IS NULL`,
		id, t0.UnixMilli(), "fake-"+id); n != 1 {
		t.Fatalf("sent row not as expected")
	}
	if !e.bodiesGone(t, id) {
		t.Fatal("bodies not deleted or body_bytes lost")
	}
	if n := e.count(t, `SELECT COUNT(*) FROM attempts WHERE message_id=? AND n=1 AND outcome='accepted'`, id); n != 1 {
		t.Fatal("attempt row missing")
	}
	if !w.LastTick().Equal(t0) {
		t.Fatalf("LastTick = %v", w.LastTick())
	}
	if s := e.logs.String(); !strings.Contains(s, id) || strings.Contains(s, rcpt) || strings.Contains(s, "code 123") || strings.Contains(s, "s@example.com") {
		t.Fatalf("log must carry the id and no address or subject: %s", s)
	}
}

func TestRetryableThenSuccess(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Hour)
	e.fake.Script(provider.SendResult{Outcome: provider.Retryable, ErrorType: model.ErrTimeout})
	w := e.worker()
	e.tick(t, w)
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='queued' AND attempts=1 AND next_attempt_at=? AND subject='code 123'`,
		id, t0.Add(30*time.Second).UnixMilli()); n != 1 {
		t.Fatal("requeued row not as expected")
	}
	e.clk.Advance(29 * time.Second)
	e.tick(t, w)
	if st, _ := e.state(t, id); st != "queued" {
		t.Fatalf("sent before backoff elapsed: %s", st)
	}
	e.clk.Advance(time.Second)
	e.tick(t, w)
	if st, n := e.state(t, id); st != "sent" || n != 2 {
		t.Fatalf("state=%s attempts=%d, want sent 2", st, n)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM attempts WHERE message_id=?`, id); n != 2 {
		t.Fatalf("attempt rows = %d, want 2", n)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM attempts WHERE message_id=? AND n=1 AND outcome='retryable' AND error_type='timeout'`, id); n != 1 {
		t.Fatal("first attempt not recorded as retryable")
	}
}

func TestAttemptsExhausted(t *testing.T) {
	e := newEnv(t, 100, 1000)
	id := e.enqueue(t, "k1", 24*time.Hour)
	for i := 0; i < constants.MaxAttempts; i++ {
		e.fake.Script(provider.SendResult{Outcome: provider.Retryable, ErrorType: model.ErrProviderUnavailable, Status: 503})
	}
	e.fake.Script(provider.SendResult{Outcome: provider.Accepted})
	w := e.worker()
	for i := 0; i < constants.MaxAttempts+2; i++ {
		e.tick(t, w)
		e.clk.Advance(2 * constants.BackoffMax)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='failed' AND attempts=? AND error_type='provider_unavailable' AND final_at IS NOT NULL`,
		id, constants.MaxAttempts); n != 1 {
		t.Fatal("failed row not as expected")
	}
	if !e.bodiesGone(t, id) {
		t.Fatal("bodies not deleted")
	}
	if n := e.count(t, `SELECT COUNT(*) FROM attempts WHERE message_id=?`, id); n != constants.MaxAttempts {
		t.Fatalf("attempts = %d, want %d", n, constants.MaxAttempts)
	}
	if len(e.fake.Sent()) != 0 {
		t.Fatal("a 9th send was made")
	}
}

func TestPermanentFails(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Hour)
	e.fake.Script(provider.SendResult{Outcome: provider.Permanent, ErrorType: model.ErrInvalidRecipient, Status: 422})
	e.tick(t, e.worker())
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='failed' AND attempts=1 AND error_type='invalid_recipient' AND final_at=?`,
		id, t0.UnixMilli()); n != 1 {
		t.Fatal("failed row not as expected")
	}
	if !e.bodiesGone(t, id) {
		t.Fatal("bodies not deleted")
	}
}

func TestProviderDailyLimitPauses(t *testing.T) {
	e := newEnv(t, 10, 2)
	ids := []string{e.enqueue(t, "k1", 24*time.Hour), e.enqueue(t, "k2", 24*time.Hour), e.enqueue(t, "k3", 24*time.Hour)}
	w := e.worker()
	e.tick(t, w)
	e.clk.Advance(time.Hour)
	e.tick(t, w)
	for _, id := range ids[:2] {
		if st, _ := e.state(t, id); st != "sent" {
			t.Fatalf("%s state %s, want sent", id, st)
		}
	}
	if st, n := e.state(t, ids[2]); st != "queued" || n != 0 {
		t.Fatalf("third: state=%s attempts=%d, want queued 0", st, n)
	}
	e.clk.Set(nextMidnight(t0).Add(-time.Millisecond))
	e.tick(t, w)
	if st, _ := e.state(t, ids[2]); st != "queued" {
		t.Fatal("sent before UTC midnight")
	}
	e.clk.Set(nextMidnight(t0))
	e.tick(t, w)
	if st, n := e.state(t, ids[2]); st != "sent" || n != 1 {
		t.Fatalf("after midnight: state=%s attempts=%d, want sent 1", st, n)
	}
}

func TestProviderMinuteLimit(t *testing.T) {
	e := newEnv(t, 1, 100)
	a, b := e.enqueue(t, "k1", time.Hour), e.enqueue(t, "k2", time.Hour)
	w := e.worker()
	e.tick(t, w)
	e.clk.Set(t0.Truncate(time.Minute).Add(time.Minute - time.Millisecond))
	e.tick(t, w)
	if st, _ := e.state(t, a); st != "sent" {
		t.Fatalf("first state %s", st)
	}
	if st, n := e.state(t, b); st != "queued" || n != 0 {
		t.Fatalf("second: state=%s attempts=%d, want queued 0", st, n)
	}
	e.clk.Set(t0.Truncate(time.Minute).Add(time.Minute))
	e.tick(t, w)
	if st, _ := e.state(t, b); st != "sent" {
		t.Fatalf("second after next minute: %s", st)
	}
}

func TestThrottled429PausesWithoutAttempt(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", 24*time.Hour)
	e.fake.Script(provider.SendResult{Outcome: provider.Throttled, Status: 429, PauseUntilUTCMidnight: true, PauseReason: provider.PauseDailyQuota})
	w := e.worker()
	e.tick(t, w)
	if n := e.count(t, `SELECT COUNT(*) FROM provider_pauses WHERE provider='provider:email:fake' AND until=? AND reason='daily_quota'`, nextMidnight(t0).UnixMilli()); n != 1 {
		t.Fatal("provider not paused until UTC midnight")
	}
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='queued' AND attempts=0 AND locked_until IS NULL`, id); n != 1 {
		t.Fatal("message not back in queue with attempts 0")
	}
	if n := e.count(t, `SELECT COUNT(*) FROM attempts`); n != 0 {
		t.Fatal("an attempt was recorded for a throttle")
	}
	if n := e.count(t, `SELECT COALESCE(SUM(count),0) FROM rate_counters WHERE scope='provider:email:fake'`); n != 0 {
		t.Fatalf("reservation not released: %d", n)
	}
	e.clk.Advance(time.Hour)
	e.tick(t, w)
	if st, _ := e.state(t, id); st != "queued" {
		t.Fatal("sent while paused")
	}
	e.clk.Set(nextMidnight(t0))
	e.tick(t, w)
	if st, n := e.state(t, id); st != "sent" || n != 1 {
		t.Fatalf("after pause: state=%s attempts=%d", st, n)
	}
}

func TestThrottledPauseFor(t *testing.T) {
	e := newEnv(t, 10, 100)
	e.enqueue(t, "k1", time.Hour)
	e.fake.Script(provider.SendResult{Outcome: provider.Throttled, Status: 429, PauseFor: 7 * time.Second, PauseReason: provider.PauseRateLimit})
	e.tick(t, e.worker())
	if n := e.count(t, `SELECT COUNT(*) FROM provider_pauses WHERE provider='provider:email:fake' AND until=? AND reason='rate_limit'`, t0.Add(7*time.Second).UnixMilli()); n != 1 {
		t.Fatal("provider not paused for PauseFor")
	}
}

func TestExpiry(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Hour)
	if err := e.st.PauseProvider(context.Background(), model.ChannelEmail, "fake", t0, nextMidnight(t0), provider.PauseDailyQuota); err != nil {
		t.Fatal(err)
	}
	w := e.worker()
	e.tick(t, w)
	e.clk.Advance(time.Hour)
	e.tick(t, w)
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='expired' AND error_type='expired' AND final_at=?`, id, t0.Add(time.Hour).UnixMilli()); n != 1 {
		t.Fatal("message not expired")
	}
	if !e.bodiesGone(t, id) {
		t.Fatal("bodies not deleted")
	}
	e.clk.Set(nextMidnight(t0))
	e.tick(t, w)
	if len(e.fake.Sent()) != 0 {
		t.Fatal("expired message was sent")
	}
}

type recordingProvider struct {
	provider.Provider
	mu  sync.Mutex
	ids []string
}

func (r *recordingProvider) Send(ctx context.Context, m model.Message, b provider.Body) provider.SendResult {
	r.mu.Lock()
	r.ids = append(r.ids, m.ID)
	r.mu.Unlock()
	return r.Provider.Send(ctx, m, b)
}

func TestNoSendAfterDeadline(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Minute)
	if _, err := e.st.ClaimDue(context.Background(), t0, 1, model.ChannelEmail, "fake"); err != nil {
		t.Fatal(err)
	}
	e.clk.Advance(constants.LeaseDuration)
	rec := &recordingProvider{Provider: e.fake}
	w := e.workerWith(clients{{model.ChannelEmail, "fake"}: rec})
	e.tick(t, w)
	if len(rec.ids) != 0 {
		t.Fatal("message past its deadline was handed to the provider")
	}
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='expired' AND error_type='expired' AND locked_until IS NULL`, id); n != 1 {
		t.Fatal("claimed message not expired")
	}
	if !e.bodiesGone(t, id) {
		t.Fatal("bodies not deleted")
	}
	if n := e.count(t, `SELECT COALESCE(SUM(count),0) FROM rate_counters WHERE scope='provider:email:fake'`); n != 0 {
		t.Fatalf("reservation kept for an unsent message: %d", n)
	}
}

func TestHeldSMSNotClaimed(t *testing.T) {
	e := newEnv(t, 10, 100)
	res, err := e.st.Enqueue(context.Background(), t0, store.EnqueueInput{
		App: "a", Channel: model.ChannelSMS, IdempotencyKey: "k1", BodyHash: sha256.Sum256([]byte("k1")),
		Recipients: []string{"+15550001"}, SMSBody: "code 123", ExpiresAt: t0.Add(time.Hour),
		PerMinute: 10, PerDay: 10, Held: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	id := res.MessageIDs[0]
	w := e.worker()
	e.tick(t, w)
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='queued' AND hold_reason='no_provider' AND provider IS NULL AND attempts=0`, id); n != 1 {
		t.Fatal("held sms changed")
	}
	e.clk.Advance(time.Hour)
	e.tick(t, w)
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='expired' AND error_type='expired' AND sms_body IS NULL`, id); n != 1 {
		t.Fatal("held sms not expired at its deadline")
	}
	if len(e.fake.Sent()) != 0 {
		t.Fatal("held sms was sent")
	}
}

func TestHeldSMSReleasedWhenProviderConfigured(t *testing.T) {
	e := newEnv(t, 10, 100)
	res, err := e.st.Enqueue(context.Background(), t0, store.EnqueueInput{
		App: "a", Channel: model.ChannelSMS, IdempotencyKey: "k1", BodyHash: sha256.Sum256([]byte("k1")),
		Recipients: []string{"+15550001"}, SMSBody: "code 123", ExpiresAt: t0.Add(time.Hour),
		PerMinute: 10, PerDay: 10, Held: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	sms := provider.NewFake()
	e.add(t, model.ChannelSMS, "fake", model.Limits{PerMinute: 10, PerDay: 10})
	w := e.workerWith(clients{{model.ChannelSMS, "fake"}: sms})
	e.tick(t, w)
	if st, _ := e.state(t, res.MessageIDs[0]); st != "sent" || len(sms.Sent()) != 1 {
		t.Fatalf("released sms: state=%s sends=%d", st, len(sms.Sent()))
	}
}

type failOnceStore struct {
	*store.Store
	failed bool
}

func (f *failOnceStore) RecordAttempt(ctx context.Context, now time.Time, id string, r provider.SendResult, started time.Time, backoff time.Duration, firstPoll time.Time, keepPin bool) (bool, error) {
	if !f.failed {
		f.failed = true
		return false, errors.New("injected crash")
	}
	return f.Store.RecordAttempt(ctx, now, id, r, started, backoff, firstPoll, keepPin)
}

// cancelOn cancels once a line with text is written, so that Run returns after the pass that logged it.
type cancelOn struct {
	io.Writer
	text   string
	cancel context.CancelFunc
}

func (c cancelOn) Write(b []byte) (int, error) {
	if strings.Contains(string(b), c.text) {
		c.cancel()
	}
	return c.Writer.Write(b)
}

// errScan is database/sql's error for a text value in a number's column, which quotes the value.
var errScan = fmt.Errorf(`sql: Scan error on column index 1, name "attempts": %w`,
	errors.New(`converting driver.Value type string ("`+rcpt+`") to a int: invalid syntax`))

type unrecordable struct{ *store.Store }

func (unrecordable) RecordAttempt(context.Context, time.Time, string, provider.SendResult, time.Time, time.Duration, time.Time, bool) (bool, error) {
	return false, errScan
}

func TestWorkerFailuresLogCauseWithoutText(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	log := slog.New(slog.NewJSONHandler(cancelOn{e.logs, "worker tick failed", cancel}, nil))
	newWorker(unrecordable{e.st}, e.pool(clients{{model.ChannelEmail, "fake"}: e.fake}), e.clk, log, half).Run(ctx)

	out := e.logs.String()
	for _, want := range []string{"recording attempt failed", id, "worker tick failed"} {
		if !strings.Contains(out, want) {
			t.Errorf("log lacks %q: %s", want, out)
		}
	}
	if n := strings.Count(out, `"cause":"*errors.errorString"`); n != 2 {
		t.Errorf("%d lines name the cause's class, want 2: %s", n, out)
	}
	if strings.Contains(out, rcpt) {
		t.Errorf("log carries a recipient: %s", out)
	}
}

func TestCrashBetweenSendAndRecord(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Hour)
	rec := &recordingProvider{Provider: e.fake}
	providers := clients{{model.ChannelEmail, "fake"}: rec}
	dying := newWorker(&failOnceStore{Store: e.st}, e.pool(providers), e.clk, e.logger(), half)
	if err := dying.Tick(context.Background()); err == nil {
		t.Fatal("Tick hid the RecordAttempt failure")
	}
	if st, n := e.state(t, id); st != "sending" || n != 0 {
		t.Fatalf("after crash: state=%s attempts=%d, want sending 0", st, n)
	}
	if !strings.Contains(e.logs.String(), id) {
		t.Fatal("crash not logged with the message id")
	}

	e.clk.Advance(constants.LeaseDuration - time.Millisecond)
	e.tick(t, e.workerWith(providers))
	if len(rec.ids) != 1 {
		t.Fatalf("resent while the lease was live: %d calls", len(rec.ids))
	}

	e.clk.Advance(time.Millisecond)
	e.tick(t, e.workerWith(providers))
	if len(rec.ids) != 2 || rec.ids[0] != id || rec.ids[1] != id {
		t.Fatalf("send calls = %v, want the same id twice", rec.ids)
	}
	if len(e.fake.Sent()) != 1 {
		t.Fatalf("deliveries = %d, want 1", len(e.fake.Sent()))
	}
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='sent' AND attempts=1 AND provider_message_id=?`, id, "fake-"+id); n != 1 {
		t.Fatal("reclaimed message not recorded as sent once")
	}
}

func TestShutdownUnclaimsWithoutAttempt(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	p := &cancellingProvider{cancel: cancel, res: provider.SendResult{Outcome: provider.Retryable, ErrorType: model.ErrTimeout}}
	w := e.workerWith(clients{{model.ChannelEmail, "fake"}: p})
	if err := w.Tick(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Tick error = %v, want context.Canceled", err)
	}
	if p.calls != 1 {
		t.Fatalf("send calls = %d, want 1", p.calls)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='queued' AND attempts=0 AND locked_until IS NULL`, id); n != 1 {
		t.Fatal("message not unclaimed on shutdown")
	}
	if n := e.count(t, `SELECT COUNT(*) FROM attempts`); n != 0 {
		t.Fatal("attempt recorded on shutdown")
	}
	if n := e.count(t, `SELECT COALESCE(SUM(count),0) FROM rate_counters WHERE scope='provider:email:fake'`); n != 0 {
		t.Fatalf("reservation leaked on shutdown: %d", n)
	}
}

type cancellingProvider struct {
	cancel func()
	res    provider.SendResult
	calls  int
}

func (c *cancellingProvider) Name() string { return "fake" }

func (c *cancellingProvider) Send(ctx context.Context, _ model.Message, _ provider.Body) provider.SendResult {
	c.calls++
	c.cancel()
	<-ctx.Done()
	return c.res
}

func TestShutdownStillRecordsAccepted(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	p := &cancellingProvider{cancel: cancel, res: provider.SendResult{Outcome: provider.Accepted, ProviderID: "p-1"}}
	w := e.workerWith(clients{{model.ChannelEmail, "fake"}: p})
	if err := w.Tick(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Tick error = %v, want context.Canceled", err)
	}
	if p.calls != 1 {
		t.Fatalf("send calls = %d, want 1", p.calls)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='sent' AND attempts=1 AND provider_message_id='p-1' AND subject IS NULL`, id); n != 1 {
		t.Fatal("accepted send not recorded on shutdown")
	}
	if n := e.count(t, `SELECT COUNT(*) FROM attempts WHERE message_id=? AND outcome='accepted'`, id); n != 1 {
		t.Fatal("accepted attempt row missing")
	}
}

func TestThrottleCleanupSurvivesShutdown(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	p := &cancellingProvider{cancel: cancel, res: provider.SendResult{Outcome: provider.Throttled, PauseFor: time.Minute, PauseReason: provider.PauseRateLimit}}
	w := e.workerWith(clients{{model.ChannelEmail, "fake"}: p})
	if err := w.Tick(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Tick error = %v, want context.Canceled", err)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='queued' AND attempts=0 AND locked_until IS NULL`, id); n != 1 {
		t.Fatal("message not unclaimed")
	}
	if n := e.count(t, `SELECT COALESCE(SUM(count),0) FROM rate_counters WHERE scope='provider:email:fake'`); n != 0 {
		t.Fatalf("reservation leaked on shutdown: %d", n)
	}
}

func TestSameProviderNameOnTwoChannels(t *testing.T) {
	e := newEnv(t, 10, 100)
	e.add(t, model.ChannelSMS, "fake", model.Limits{PerMinute: 10, PerDay: 100})
	mail := e.enqueue(t, "k1", time.Hour)
	res, err := e.st.Enqueue(context.Background(), t0, store.EnqueueInput{
		App: "a", Channel: model.ChannelSMS, IdempotencyKey: "k2", BodyHash: sha256.Sum256([]byte("k2")),
		Recipients: []string{"+15550001"}, SMSBody: "code 123", ExpiresAt: t0.Add(time.Hour),
		PerMinute: 10, PerDay: 10, Provider: "fake",
	})
	if err != nil {
		t.Fatal(err)
	}
	sms := provider.NewFake()
	e.tick(t, e.workerWith(clients{{model.ChannelEmail, "fake"}: e.fake, {model.ChannelSMS, "fake"}: sms}))
	if got := e.fake.Sent(); len(got) != 1 || got[0].ID != mail {
		t.Fatalf("email provider sent %+v", got)
	}
	if got := sms.Sent(); len(got) != 1 || got[0].ID != res.MessageIDs[0] {
		t.Fatalf("sms provider sent %+v", got)
	}
	for _, scope := range []string{"provider:email:fake", "provider:sms:fake"} {
		if n := e.count(t, `SELECT count FROM rate_counters WHERE scope=? AND window_kind='day'`, scope); n != 1 {
			t.Fatalf("%s day counter = %d, want 1", scope, n)
		}
	}
}

func TestQueuedMessageSurvivesConfigRemoval(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Hour)
	e.tick(t, e.worker())
	sent := e.fake.Sent()
	if len(sent) != 1 || sent[0].ID != id || sent[0].Sender != "S <s@example.com>" || sent[0].App != "a" {
		t.Fatalf("sent = %+v", sent)
	}
}

// slowProvider advances the fake clock by SendTimeout per send and probes /healthz while the send is in flight.
type slowProvider struct {
	*provider.Fake
	clk    *clock.Fake
	health http.Handler
	codes  []int
}

func (s *slowProvider) Send(ctx context.Context, m model.Message, b provider.Body) provider.SendResult {
	s.clk.Advance(constants.SendTimeout)
	rec := httptest.NewRecorder()
	s.health.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	s.codes = append(s.codes, rec.Code)
	return s.Fake.Send(ctx, m, b)
}

func TestHealthStaysOkWhileSlowSendsProgress(t *testing.T) {
	e := newEnv(t, 100, 1000)
	sp := &slowProvider{Fake: e.fake, clk: e.clk}
	w := e.workerWith(clients{{model.ChannelEmail, "fake"}: sp})
	sp.health = health.Handler(e.st, w.LastTick, e.clk)
	e.tick(t, w)
	for i := range constants.DispatchBatch {
		e.enqueue(t, fmt.Sprintf("k%d", i), time.Hour)
	}
	e.tick(t, w)
	if time.Duration(len(sp.codes))*constants.SendTimeout <= constants.WorkerFresh {
		t.Fatalf("tick too short to exercise freshness: %d sends", len(sp.codes))
	}
	for i, c := range sp.codes {
		if c != http.StatusOK {
			t.Fatalf("healthz during send %d = %d, want 200 (codes %v)", i+1, c, sp.codes)
		}
	}
	e.clk.Advance(constants.WorkerFresh + time.Millisecond)
	rec := httptest.NewRecorder()
	sp.health.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("healthz after the loop stopped = %d, want 503", rec.Code)
	}
}

func TestSendStopsAtIdempotencySafetyMargin(t *testing.T) {
	cutoff := t0.Add(constants.MaxSendWindow - constants.IdempotencySafetyMargin)
	for _, c := range []struct {
		name  string
		at    time.Time
		state string
		calls int
	}{
		{"1ms before", cutoff.Add(-time.Millisecond), "sent", 1},
		{"at", cutoff, "expired", 0},
		{"after", cutoff.Add(time.Minute), "expired", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t, 10, 100)
			id := e.enqueue(t, "k1", constants.MaxSendWindow)
			rec := &recordingProvider{Provider: e.fake}
			e.clk.Set(c.at)
			e.tick(t, e.workerWith(clients{{model.ChannelEmail, "fake"}: rec}))
			if st, _ := e.state(t, id); st != c.state || len(rec.ids) != c.calls {
				t.Fatalf("state=%s calls=%d, want %s %d", st, len(rec.ids), c.state, c.calls)
			}
		})
	}
}

type noExpireStore struct{ *store.Store }

func (noExpireStore) ExpireDue(context.Context, time.Time) (int, error) { return 0, nil }

func TestClaimedMessageExpiredAtIdempotencySafetyMargin(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", constants.MaxSendWindow)
	e.clk.Set(t0.Add(constants.MaxSendWindow - constants.IdempotencySafetyMargin))
	rec := &recordingProvider{Provider: e.fake}
	w := newWorker(noExpireStore{e.st}, e.pool(clients{{model.ChannelEmail, "fake"}: rec}), e.clk, e.logger(), half)
	e.tick(t, w)
	if len(rec.ids) != 0 {
		t.Fatal("message inside the safety margin was handed to the provider")
	}
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='expired' AND error_type='expired' AND subject IS NULL`, id); n != 1 {
		t.Fatal("claimed message not expired")
	}
	if n := e.count(t, `SELECT COALESCE(SUM(count),0) FROM rate_counters WHERE scope='provider:email:fake'`); n != 0 {
		t.Fatalf("reservation kept for an unsent message: %d", n)
	}
}

func TestProviderAuthFailurePausesWithoutFailing(t *testing.T) {
	e := newEnv(t, 10, 100)
	e.remove(t, model.ChannelEmail, "fake")
	e.add(t, model.ChannelEmail, "resend", model.Limits{PerMinute: 10, PerDay: 100})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"statusCode":401,"name":"missing_api_key","message":"Missing API key"}`)
	}))
	t.Cleanup(srv.Close)
	ids := []string{e.enqueueVia(t, "k1", time.Hour, "resend"), e.enqueueVia(t, "k2", time.Hour, "resend")}
	w := e.workerWith(clients{{model.ChannelEmail, "resend"}: provider.NewResend("k", srv.Client(), srv.URL)})
	e.tick(t, w)
	if n := e.count(t, `SELECT COUNT(*) FROM provider_pauses WHERE provider='provider:email:resend' AND until=? AND reason='auth'`,
		t0.Add(constants.AuthPause).UnixMilli()); n != 1 {
		t.Fatal("provider not paused for AuthPause with reason auth")
	}
	for _, id := range ids {
		if st, n := e.state(t, id); st != "queued" || n != 0 {
			t.Fatalf("%s: state=%s attempts=%d, want queued 0", id, st, n)
		}
	}
	if n := e.count(t, `SELECT COUNT(*) FROM attempts`); n != 0 {
		t.Fatalf("attempts recorded for an auth failure: %d", n)
	}
}

func TestIdleTickWritesNothing(t *testing.T) {
	e := newEnv(t, 10, 100)
	ctx := context.Background()
	conn, err := e.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	version := func() int {
		var v int
		if err := conn.QueryRowContext(ctx, `PRAGMA data_version`).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	w := e.worker()
	before := version()
	e.tick(t, w)
	if after := version(); after != before {
		t.Fatalf("empty tick committed a write: data_version %d -> %d", before, after)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM rate_counters`); n != 0 {
		t.Fatalf("empty tick touched rate_counters: %d rows", n)
	}

	e.enqueue(t, "k1", time.Hour)
	e.fake.Script(provider.SendResult{Outcome: provider.Retryable, ErrorType: model.ErrTimeout})
	e.tick(t, w)
	e.clk.Advance(time.Second)
	before = version()
	e.tick(t, w)
	if after := version(); after != before {
		t.Fatalf("tick with nothing due committed a write: data_version %d -> %d", before, after)
	}
}

// Verification §2: under today's config shape every stored key equals what the provider name produced.
func TestInstanceScopesByteIdentical(t *testing.T) {
	e := newEnv(t, 10, 100)
	doc := `{"apps":[{"id":"app1","channels":{"email":{"per_minute":10,"per_day":100,"senders":["S <s@example.com>"]}}}],
		"providers":{"email":{"name":"resend","per_minute":10,"per_day":100}}}`
	getenv := map[string]string{"COMMSGUN_CONFIG": doc, "RESEND_API_KEY": "re_test", "CREDENTIALS_KEY": strings.Repeat("k", 32)}
	cfg, err := config.Load(func(k string) string { return getenv[k] })
	if err != nil {
		t.Fatal(err)
	}
	e.remove(t, model.ChannelEmail, "fake")
	e.add(t, model.ChannelEmail, cfg.Providers[model.ChannelEmail].Type, model.Limits{PerMinute: 10, PerDay: 100})
	app := cfg.Apps["app1"]
	body := `{"channel":"email","to":["` + rcpt + `"],"from":"S <s@example.com>","subject":"s","text":"t"}`
	if _, f := enqueue.Submit(context.Background(), e.st, e.clk.Now(), &app, "k1", []byte(body), "127.0.0.1"); f != nil {
		t.Fatalf("submit: %+v", f)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprint(w, `{"statusCode":429,"name":"rate_limit_exceeded","message":"Too many requests"}`)
	}))
	t.Cleanup(srv.Close)
	e.tick(t, e.workerWith(clients{{model.ChannelEmail, "resend"}: provider.NewResend("k", srv.Client(), srv.URL)}))

	str := func(q string) []string {
		t.Helper()
		rows, err := e.db.Query(q)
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
	for q, want := range map[string]string{
		`SELECT provider FROM messages`:                                          "[resend]",
		`SELECT DISTINCT scope FROM rate_counters WHERE scope LIKE 'provider:%'`: "[provider:email:resend]",
		`SELECT provider FROM provider_pauses`:                                   "[provider:email:resend]",
	} {
		if got := fmt.Sprint(str(q)); got != want {
			t.Errorf("%s = %s, want %s", q, got, want)
		}
	}
}
