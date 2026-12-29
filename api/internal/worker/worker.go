// Package worker dispatches queued messages to providers within their limits.
package worker

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/pool"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/store"
)

type dispatchStore interface {
	HasDue(ctx context.Context, now time.Time, channel model.Channel, instance string) (bool, error)
	ClaimDue(ctx context.Context, now time.Time, limit int, channel model.Channel, instance string) ([]store.ClaimedMessage, error)
	ProviderReserve(ctx context.Context, now time.Time, channel model.Channel, instance string, revision time.Time, limits model.Limits) (bool, time.Time, string, error)
	ProviderRelease(ctx context.Context, now time.Time, channel model.Channel, instance string) error
	PauseProvider(ctx context.Context, channel model.Channel, instance string, revision, until time.Time, reason string) error
	RecordAttempt(ctx context.Context, now time.Time, id string, r provider.SendResult, started time.Time, backoff time.Duration, firstPoll time.Time, keepPin bool) (moved bool, err error)
	Unclaim(ctx context.Context, now time.Time, id string, keepPin bool) error
	ExpireDue(ctx context.Context, now time.Time) (int, error)
	ExpireClaimed(ctx context.Context, now time.Time, id string) error
	FailRefused(ctx context.Context, now time.Time, channel model.Channel) (int, error)
	ReleaseHeld(ctx context.Context, channel model.Channel, instance string) (int, error)
	HoldQueued(ctx context.Context, channel model.Channel) (int, error)
}

// instances lists a channel's enabled providers in turn order.
type instances interface {
	Enabled(ctx context.Context, channel model.Channel) ([]pool.Instance, error)
}

type Worker struct {
	st  dispatchStore
	in  instances
	clk clock.Clock
	log *slog.Logger
	rnd func() float64

	mu       sync.Mutex
	lastTick time.Time
}

func New(st *store.Store, in instances, clk clock.Clock, log *slog.Logger, rnd func() float64) *Worker {
	return newWorker(st, in, clk, log, rnd)
}

func newWorker(st dispatchStore, in instances, clk clock.Clock, log *slog.Logger, rnd func() float64) *Worker {
	return &Worker{st: st, in: in, clk: clk, log: log, rnd: rnd}
}

// Backoff is the delay before attempt+1: min(base·2^(attempt-1), max) with ±BackoffJitter.
func Backoff(attempt int, rnd func() float64) time.Duration {
	d := constants.BackoffBase
	for i := 1; i < attempt && d < constants.BackoffMax; i++ {
		d *= 2
	}
	d = min(d, constants.BackoffMax)
	mult := 1 - constants.BackoffJitter + 2*constants.BackoffJitter*rnd()
	return time.Duration(float64(d) * mult)
}

func (w *Worker) LastTick() time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.lastTick
}

func (w *Worker) Run(ctx context.Context) {
	t := time.NewTicker(constants.WorkerTick)
	defer t.Stop()
	for {
		if err := w.Tick(ctx); err != nil && ctx.Err() == nil {
			w.log.Error("worker tick failed", "cause", store.CauseClass(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// beat marks the worker live; it runs before each claim and when a pass completes.
func (w *Worker) beat() {
	now := w.clk.Now()
	w.mu.Lock()
	w.lastTick = now
	w.mu.Unlock()
}

// Tick runs one dispatch pass.
func (w *Worker) Tick(ctx context.Context) error {
	start := w.clk.Now()
	if n, err := w.st.ExpireDue(ctx, start); err != nil {
		return err
	} else if n > 0 {
		w.log.Info("messages expired", "count", n)
	}
	for _, ch := range model.Channels() {
		if err := w.channel(ctx, ch); err != nil {
			return err
		}
	}
	w.beat()
	return nil
}

// channel gives each enabled provider of ch one message a round, longest without a turn first, for up to
// DispatchBatch rounds. A provider that cannot send now, or whose send went wrong, is out for the tick.
func (w *Worker) channel(ctx context.Context, ch model.Channel) error {
	turn, err := w.in.Enabled(ctx, ch)
	if err != nil {
		return err
	}
	if len(turn) == 0 {
		n, err := w.st.HoldQueued(ctx, ch)
		if n > 0 {
			w.log.Warn("messages held: the channel has no enabled provider", "channel", string(ch), "count", n)
		}
		return err
	}
	if _, err := w.st.ReleaseHeld(ctx, ch, turn[0].ID); err != nil {
		return err
	}
	if n, err := w.st.FailRefused(ctx, w.clk.Now(), ch); err != nil {
		return err
	} else if n > 0 {
		w.log.Warn("messages failed: every enabled provider refused them", "channel", string(ch), "count", n)
	}
	for range constants.DispatchBatch {
		var next []pool.Instance
		for _, in := range turn {
			done, err := w.dispatch(ctx, in)
			if err != nil {
				return err
			}
			if !done {
				next = append(next, in)
			}
		}
		turn = next
	}
	return nil
}

// dispatch sends the oldest due message in may take; done reports that in is out for the tick.
func (w *Worker) dispatch(ctx context.Context, in pool.Instance) (done bool, err error) {
	if ctx.Err() != nil {
		return true, ctx.Err()
	}
	if in.Client == nil {
		return true, nil
	}
	ch, id := in.Channel, in.ID
	w.beat()
	now := w.clk.Now()
	if due, err := w.st.HasDue(ctx, now, ch, id); err != nil || !due {
		return true, err
	}
	ok, _, _, err := w.st.ProviderReserve(ctx, now, ch, id, in.Revision, in.Limits)
	if err != nil || !ok {
		return true, err
	}
	release := func() error { return w.st.ProviderRelease(context.WithoutCancel(ctx), now, ch, id) }
	claimed, err := w.st.ClaimDue(ctx, now, 1, ch, id)
	if err != nil || len(claimed) == 0 {
		return true, errors.Join(err, release())
	}
	m := claimed[0]
	if !now.Before(store.SendDeadline(m.CreatedAt, m.ExpiresAt)) {
		if err := w.st.ExpireClaimed(context.WithoutCancel(ctx), now, m.ID); err != nil {
			return true, errors.Join(err, release())
		}
		w.log.Info("message expired before send", "message_id", m.ID)
		return false, release()
	}
	return w.send(ctx, now, in, m)
}

// send delivers one claimed message; done reports that its provider is out for the tick.
func (w *Worker) send(ctx context.Context, reservedAt time.Time, in pool.Instance, m store.ClaimedMessage) (done bool, err error) {
	sctx, cancel := context.WithTimeout(ctx, constants.SendTimeout)
	started := w.clk.Now()
	res := in.Client.Send(sctx, m.Message, m.Body)
	cancel()

	// Cleanup and an accepted send's record must survive shutdown, hence the uncancellable context.
	bg := context.WithoutCancel(ctx)
	now := w.clk.Now()
	// Only this provider may retry a message it may have accepted, now or in an earlier send.
	keepPin := res.Unsure || m.Pinned
	if ctx.Err() != nil && res.Outcome != provider.Accepted {
		w.log.Info("send interrupted by shutdown", "message_id", m.ID)
		err := errors.Join(ctx.Err(), w.st.Unclaim(bg, now, m.ID, keepPin))
		if !res.Unsure {
			err = errors.Join(err, w.st.ProviderRelease(bg, reservedAt, in.Channel, in.ID))
		}
		return true, err
	}

	if res.Outcome == provider.Throttled {
		until := now.Add(res.PauseFor)
		if res.PauseUntilUTCMidnight {
			until = time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
		}
		err := errors.Join(
			w.st.ProviderRelease(bg, reservedAt, in.Channel, in.ID),
			w.st.PauseProvider(bg, in.Channel, in.ID, in.Revision, until, res.PauseReason),
			w.st.Unclaim(bg, now, m.ID, keepPin),
		)
		w.log.Warn("provider throttled", "message_id", m.ID, "provider", in.ID, "reason", res.PauseReason, "until", until)
		return true, err
	}

	var firstPoll time.Time
	if _, ok := in.Client.(provider.StatusChecker); ok && res.Outcome == provider.Accepted {
		firstPoll = now.Add(constants.PollSchedule[0])
	}
	moved, err := w.st.RecordAttempt(bg, now, m.ID, res, started, Backoff(m.Attempts+1, w.rnd), firstPoll, keepPin)
	if err != nil {
		w.log.Error("recording attempt failed; its lease will end and the same provider send it again",
			"message_id", m.ID, "cause", store.CauseClass(err))
		return true, err
	}
	if moved {
		err = w.st.ProviderRelease(bg, reservedAt, in.Channel, in.ID)
	}
	w.log.Info("send attempt", "message_id", m.ID, "provider", in.ID, "outcome", outcomeName(res.Outcome),
		"error_type", string(res.ErrorType), "moved", moved)
	return res.Outcome == provider.Retryable || ctx.Err() != nil, errors.Join(err, ctx.Err())
}

func outcomeName(o provider.Outcome) model.Outcome {
	switch o {
	case provider.Accepted:
		return model.OutcomeAccepted
	case provider.Retryable:
		return model.OutcomeRetryable
	}
	return model.OutcomePermanent
}
