package worker

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/health"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
)

const email = model.ChannelEmail

// pair is newEnv with a second email provider "b" beside "fake", each with its own client.
func pair(t *testing.T, a, b model.Limits) (e *env, fa, fb *provider.Fake, w *Worker) {
	t.Helper()
	e = newEnv(t, a.PerMinute, a.PerDay)
	e.add(t, email, "b", b)
	fa, fb = e.fake, provider.NewFake()
	return e, fa, fb, e.workerWith(clients{{email, "fake"}: fa, {email, "b"}: fb})
}

func (e *env) enqueueN(t *testing.T, from, n int) []string {
	t.Helper()
	ids := make([]string, n)
	for i := range n {
		ids[i] = e.enqueue(t, fmt.Sprintf("k%d", from+i), 24*time.Hour)
	}
	return ids
}

func plenty() model.Limits { return model.Limits{PerMinute: 100, PerDay: 1000} }

func TestRoundRobinAlternates(t *testing.T) {
	e, a, b, w := pair(t, plenty(), plenty())
	ids := e.enqueueN(t, 0, 6)
	e.tick(t, w)
	if got := []int{len(a.Sent()), len(b.Sent())}; got[0] != 3 || got[1] != 3 {
		t.Fatalf("sent %v, want 3 each", got)
	}
	for i := range ids[1:] {
		if n := e.count(t, `SELECT COUNT(DISTINCT provider) FROM messages WHERE id IN (?,?)`, ids[i], ids[i+1]); n != 2 {
			t.Fatalf("messages %d and %d went through one provider", i, i+1)
		}
	}
	if n := e.count(t, `SELECT COUNT(*) FROM messages m JOIN attempts a ON a.message_id=m.id WHERE a.provider<>m.provider`); n != 0 {
		t.Fatal("an attempt names another provider than its message")
	}
}

// TestTurnsHoldAcrossTicks: one message a tick, the usual load, still alternates.
func TestTurnsHoldAcrossTicks(t *testing.T) {
	e, a, b, w := pair(t, plenty(), plenty())
	for i := range 6 {
		e.enqueueN(t, i, 1)
		e.tick(t, w)
		if d := len(a.Sent()) - len(b.Sent()); d < -1 || d > 1 {
			t.Fatalf("after %d messages: %d and %d", i+1, len(a.Sent()), len(b.Sent()))
		}
	}
	if len(a.Sent()) != 3 || len(b.Sent()) != 3 {
		t.Fatalf("%d and %d, want 3 each", len(a.Sent()), len(b.Sent()))
	}
}

func TestQuotaSpillsToTheOtherProvider(t *testing.T) {
	e, a, b, w := pair(t, model.Limits{PerMinute: 100, PerDay: 2}, model.Limits{PerMinute: 100, PerMonth: 5})
	e.enqueueN(t, 0, 10)
	e.tick(t, w)
	e.tick(t, w)
	if len(a.Sent()) != 2 || len(b.Sent()) != 5 {
		t.Fatalf("%d and %d, want the day limit 2 and the month limit 5", len(a.Sent()), len(b.Sent()))
	}
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE state='queued' AND attempts=0 AND hold_reason IS NULL`); n != 3 {
		t.Fatalf("%d queued, want 3", n)
	}
	// The day's quota returns at midnight, the month's does not.
	e.clk.Set(nextMidnight(t0))
	e.tick(t, w)
	if len(a.Sent()) != 4 || len(b.Sent()) != 5 {
		t.Fatalf("next day: %d and %d, want 4 and 5", len(a.Sent()), len(b.Sent()))
	}
}

func TestPausedProviderLeavesTheLoadToTheOther(t *testing.T) {
	e, a, b, w := pair(t, plenty(), plenty())
	a.Script(provider.SendResult{Outcome: provider.Throttled, Status: 401, ErrorType: model.ErrAuth, PauseFor: constants.AuthPause, PauseReason: provider.PauseAuth})
	e.enqueueN(t, 0, constants.DispatchBatch)
	e.tick(t, w)
	if len(a.Sent()) != 0 || len(b.Sent()) != constants.DispatchBatch {
		t.Fatalf("%d and %d, want all through b", len(a.Sent()), len(b.Sent()))
	}
	if n := e.count(t, `SELECT COUNT(*) FROM attempts WHERE outcome<>'accepted'`); n != 0 {
		t.Fatal("the pause cost a message an attempt")
	}
}

func TestRefusedMessageGoesToTheOtherInTheSameTick(t *testing.T) {
	e, a, b, w := pair(t, plenty(), plenty())
	refusal := provider.SendResult{Outcome: provider.Permanent, Status: 403, ErrorType: model.ErrSenderNotVerified}
	a.Script(refusal)
	b.Script(refusal)
	ids := e.enqueueN(t, 0, 1)
	e.tick(t, w)
	if len(a.Sent())+len(b.Sent()) != 0 {
		t.Fatal("a scripted refusal was sent")
	}
	if st, n := e.state(t, ids[0]); st != "failed" || n != 2 {
		t.Fatalf("state=%s attempts=%d, want failed after both refused it", st, n)
	}
	// Moving on gave the first one's slot back; the last refusal keeps it, as one provider's always did.
	if n := e.count(t, `SELECT SUM(count) FROM rate_counters WHERE window_kind='day' AND scope LIKE 'provider:%'`); n != 1 {
		t.Fatalf("%d slots used, want 1", n)
	}
	a.Script(refusal)
	ids = e.enqueueN(t, 1, 1)
	e.tick(t, w)
	if st, _ := e.state(t, ids[0]); st != "sent" || len(b.Sent()) != 1 {
		t.Fatalf("state=%s, b sent %d", st, len(b.Sent()))
	}
}

// TestUnsureSendStaysWithItsProvider: b sending it too could deliver it twice.
func TestUnsureSendStaysWithItsProvider(t *testing.T) {
	for _, c := range []struct {
		unsure bool
		by     string
	}{{true, "fake"}, {false, "b"}} {
		t.Run(fmt.Sprint(c.unsure), func(t *testing.T) {
			e, a, b, w := pair(t, plenty(), plenty())
			a.Script(provider.SendResult{Outcome: provider.Retryable, ErrorType: model.ErrTimeout, Unsure: c.unsure})
			id := e.enqueueN(t, 0, 1)[0]
			e.tick(t, w)
			if len(b.Sent()) == 1 {
				// b had the first turn: give the next message to a.
				id = e.enqueueN(t, 1, 1)[0]
				e.tick(t, w)
			}
			if st, n := e.state(t, id); st != "queued" || n != 1 {
				t.Fatalf("state=%s attempts=%d, want queued 1", st, n)
			}
			// The turn is b's.
			e.clk.Advance(Backoff(1, half))
			e.tick(t, w)
			if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='sent' AND provider=?`, id, c.by); n != 1 {
				t.Fatalf("not sent by %s", c.by)
			}
		})
	}
}

// TestFailingProviderIsOutForTheTick: an outage must not use up an attempt of every due message at once.
func TestFailingProviderIsOutForTheTick(t *testing.T) {
	e, a, b, w := pair(t, plenty(), plenty())
	down := provider.SendResult{Outcome: provider.Retryable, Status: 503, ErrorType: model.ErrProviderUnavailable}
	a.Script(down, down, down, down)
	e.enqueueN(t, 0, 6)
	e.tick(t, w)
	if n := e.count(t, `SELECT COUNT(*) FROM attempts WHERE provider='fake'`); n != 1 {
		t.Fatalf("%d attempts through the failing provider, want 1", n)
	}
	if len(b.Sent()) != constants.DispatchBatch {
		t.Fatalf("b sent %d, want a full batch", len(b.Sent()))
	}
}

func TestChannelWithoutProviderHoldsThenReleases(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Hour)
	e.remove(t, email, "fake")
	e.tick(t, e.worker())
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='queued' AND hold_reason='no_provider' AND attempts=0`, id); n != 1 {
		t.Fatal("message not held")
	}
	if !strings.Contains(e.logs.String(), "messages held") {
		t.Fatal("the hold is not logged")
	}
	e.add(t, email, "new", plenty())
	f := provider.NewFake()
	e.tick(t, e.workerWith(clients{{email, "new"}: f}))
	if st, _ := e.state(t, id); st != "sent" || len(f.Sent()) != 1 {
		t.Fatalf("state=%s after a provider was added", st)
	}
}

// TestUnusableProviderAlerts: with no client the message waits, and its age turns /healthz/backlog.
func TestUnusableProviderAlerts(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", 24*time.Hour)
	w := e.workerWith(clients{})
	h := health.Handler(e.st, w.LastTick, e.clk)
	code := func() int {
		e.tick(t, w)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz/backlog", nil))
		return rec.Code
	}
	if c := code(); c != http.StatusOK {
		t.Fatalf("backlog %d at once", c)
	}
	e.clk.Advance(constants.BacklogThreshold + time.Minute)
	if c := code(); c != http.StatusServiceUnavailable {
		t.Fatalf("backlog %d with a stuck message", c)
	}
	if st, n := e.state(t, id); st != "queued" || n != 0 {
		t.Fatalf("state=%s attempts=%d", st, n)
	}
	if n := strings.Count(e.logs.String(), "provider unusable"); n != 1 {
		t.Fatalf("logged %d times, want once", n)
	}
}

func TestShutdownKeepsAnUnsureSendsSlotAndPin(t *testing.T) {
	e := newEnv(t, 10, 100)
	id := e.enqueue(t, "k1", time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	p := &cancellingProvider{cancel: cancel, res: provider.SendResult{Outcome: provider.Retryable, ErrorType: model.ErrTimeout, Unsure: true}}
	if err := e.workerWith(clients{{email, "fake"}: p}).Tick(ctx); err == nil {
		t.Fatal("Tick hid the shutdown")
	}
	if n := e.count(t, `SELECT COUNT(*) FROM messages WHERE id=? AND state='queued' AND attempts=0 AND pinned_until IS NOT NULL`, id); n != 1 {
		t.Fatal("message not left to its provider")
	}
	if n := e.count(t, `SELECT SUM(count) FROM rate_counters WHERE scope='provider:email:fake' AND window_kind='day'`); n != 1 {
		t.Fatalf("%d slots, want the one it may have used", n)
	}
}
