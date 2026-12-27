package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
)

func addProvider(t *testing.T, s *Store, id string, l model.Limits) Provider {
	t.Helper()
	p := Provider{Channel: model.ChannelEmail, ID: id, Type: "resend", Label: "L " + id, Credential: []byte("sealed-" + id),
		Limits: l, Enabled: true}
	if err := s.CreateProvider(context.Background(), t0, p); err != nil {
		t.Fatal(err)
	}
	return p
}

func enabledIDs(t *testing.T, s *Store) (ids []string) {
	t.Helper()
	ps, err := s.EnabledProviders(context.Background(), model.ChannelEmail)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		ids = append(ids, p.ID)
	}
	return ids
}

func TestProviderCRUD(t *testing.T) {
	s, ctx := newStore(t), context.Background()
	p := addProvider(t, s, "a", model.Limits{PerMinute: 60, PerMonth: 500})
	got, err := s.FindProvider(ctx, model.ChannelEmail, "a")
	if err != nil || got.Label != "L a" || string(got.Credential) != "sealed-a" || got.Limits != p.Limits || !got.Enabled || !got.CreatedAt.Equal(t0.Truncate(time.Millisecond)) {
		t.Fatalf("found %+v (%v)", got, err)
	}
	twin := p
	twin.ID, twin.Label = "b", "l A"
	if err := s.CreateProvider(ctx, t0, twin); !errors.Is(err, ErrLabelTaken) {
		t.Fatalf("same label ignoring case: %v", err)
	}
	addProvider(t, s, "b", model.Limits{PerMinute: 1, PerDay: 1})

	// An update without a credential keeps it, and ends the pause.
	if err := s.PauseProvider(ctx, model.ChannelEmail, "a", t0, t0.Add(time.Hour), "auth"); err != nil {
		t.Fatal(err)
	}
	p.Label, p.Credential, p.Limits, p.Enabled = "Renamed", nil, model.Limits{PerMinute: 5, PerDay: 10}, false
	if err := s.UpdateProvider(ctx, t0.Add(time.Minute), p); err != nil {
		t.Fatal(err)
	}
	got, err = s.FindProvider(ctx, model.ChannelEmail, "a")
	if err != nil || got.Label != "Renamed" || string(got.Credential) != "sealed-a" || got.Limits != p.Limits || got.Enabled || !got.UpdatedAt.Equal(t0.Add(time.Minute)) {
		t.Fatalf("updated %+v (%v)", got, err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM provider_pauses`); n != 0 {
		t.Fatal("the pause outlived the update")
	}
	p.Label = "L b"
	if err := s.UpdateProvider(ctx, t0, p); !errors.Is(err, ErrLabelTaken) {
		t.Fatalf("rename to a taken label: %v", err)
	}
	if ids := enabledIDs(t, s); len(ids) != 1 || ids[0] != "b" {
		t.Fatalf("enabled %v, want only b", ids)
	}
}

func TestDeletedProviderKeepsItsLabelAndIDWithoutTheCredential(t *testing.T) {
	s, ctx := newStore(t), context.Background()
	p := addProvider(t, s, "resend", model.Limits{PerMinute: 60, PerDay: 100})
	id := enqueueOne(t, s, "k", t0)
	if err := s.DeleteProvider(ctx, t0, model.ChannelEmail, "resend"); err != nil {
		t.Fatal(err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM providers WHERE credential IS NOT NULL`); n != 0 {
		t.Fatal("the credential outlived the provider")
	}
	if _, err := s.FindProvider(ctx, model.ChannelEmail, "resend"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("found a deleted provider: %v", err)
	}
	if err := s.DeleteProvider(ctx, t0, model.ChannelEmail, "resend"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
	if err := s.UpdateProvider(ctx, t0, p); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update after delete: %v", err)
	}
	m, _, err := s.GetMessage(ctx, id)
	if err != nil || m.ProviderLabel == nil || *m.ProviderLabel != "L resend" {
		t.Fatalf("label %v (%v)", m.ProviderLabel, err)
	}
	if added, err := s.ImportProvider(ctx, t0, p); err != nil || added {
		t.Fatalf("import revived a deleted provider: %v %v", added, err)
	}
	p.ID = "resend-2"
	if err := s.CreateProvider(ctx, t0, p); err != nil {
		t.Fatalf("a deleted provider's label is free again: %v", err)
	}
}

func TestImportProviderOnce(t *testing.T) {
	s, ctx := newStore(t), context.Background()
	p := Provider{Channel: model.ChannelEmail, ID: "resend", Type: "resend", Label: "Resend", Limits: model.Limits{PerMinute: 60, PerDay: 100}, Enabled: true}
	if added, err := s.ImportProvider(ctx, t0, p); err != nil || !added {
		t.Fatalf("first import: %v %v", added, err)
	}
	p.Limits.PerDay = 5
	if added, err := s.ImportProvider(ctx, t0, p); err != nil || added {
		t.Fatalf("second import: %v %v", added, err)
	}
	if got, err := s.FindProvider(ctx, model.ChannelEmail, "resend"); err != nil || got.Limits.PerDay != 100 {
		t.Fatalf("the import overwrote the row: %+v (%v)", got, err)
	}
}

func TestClaimGivesTheLastTurn(t *testing.T) {
	s, ctx := newStore(t), context.Background()
	for _, id := range []string{"a", "b", "c"} {
		addProvider(t, s, id, model.Limits{PerMinute: 60, PerDay: 100})
	}
	for i, want := range []string{"a", "b", "c", "a"} {
		next, err := s.NextProvider(ctx, model.ChannelEmail)
		if err != nil || next != want || enabledIDs(t, s)[0] != want {
			t.Fatalf("turn %d: %q (%v), want %q", i, next, err, want)
		}
		if got, err := s.ClaimDue(ctx, t0, 1, model.ChannelEmail, next); err != nil || len(got) != 0 {
			t.Fatal(got, err)
		}
		if again, _ := s.NextProvider(ctx, model.ChannelEmail); again != want {
			t.Fatal("a claim of nothing used the turn")
		}
		enqueueOne(t, s, "k"+string(rune('0'+i)), t0)
		if got, err := s.ClaimDue(ctx, t0, 1, model.ChannelEmail, next); err != nil || len(got) != 1 || *got[0].Provider != want {
			t.Fatal(got, err)
		}
	}
	if next, err := s.NextProvider(ctx, model.ChannelSMS); err != nil || next != "" {
		t.Fatalf("sms next %q (%v)", next, err)
	}
}

func claimBy(t *testing.T, s *Store, now time.Time, id string) []ClaimedMessage {
	t.Helper()
	got, err := s.ClaimDue(context.Background(), now, 1, model.ChannelEmail, id)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// TestPin: a message whose send may have been accepted stays with its provider for PinWindow, also after a crash.
func TestPin(t *testing.T) {
	ctx := context.Background()
	retry := provider.SendResult{Outcome: provider.Retryable, ErrorType: model.ErrTimeout}
	now := t0.Add(time.Second)

	t.Run("a clear refusal frees it", func(t *testing.T) {
		s := newStore(t)
		id := enqueueOne(t, s, "k", t0)
		m := claimBy(t, s, t0, "a")
		if m[0].Pinned {
			t.Fatal("a first claim is not pinned")
		}
		if _, err := s.RecordAttempt(ctx, t0, id, retry, t0, time.Second, time.Time{}, false); err != nil {
			t.Fatal(err)
		}
		if got := claimBy(t, s, now, "b"); len(got) != 1 || *got[0].Provider != "b" {
			t.Fatalf("b claimed %+v", got)
		}
	})
	t.Run("an unclear end keeps it until the window ends", func(t *testing.T) {
		s := newStore(t)
		id := enqueueOne(t, s, "k", t0)
		claimBy(t, s, t0, "a")
		if _, err := s.RecordAttempt(ctx, t0, id, retry, t0, time.Second, time.Time{}, true); err != nil {
			t.Fatal(err)
		}
		if got := claimBy(t, s, now, "b"); len(got) != 0 {
			t.Fatal("b took a message a may have sent")
		}
		if due, err := s.HasDue(ctx, now, model.ChannelEmail, "b"); err != nil || due {
			t.Fatalf("HasDue for b: %v %v", due, err)
		}
		again := claimBy(t, s, now, "a")
		if len(again) != 1 || !again[0].Pinned {
			t.Fatalf("a claimed %+v, want it pinned", again)
		}
		// The second claim does not extend the window.
		if err := s.Unclaim(ctx, now, id, true); err != nil {
			t.Fatal(err)
		}
		end := t0.Add(constants.PinWindow)
		if got := claimBy(t, s, end.Add(-time.Millisecond), "b"); len(got) != 0 {
			t.Fatal("b took it inside the window")
		}
		got := claimBy(t, s, end, "b")
		if len(got) != 1 || got[0].Pinned {
			t.Fatalf("after the window b claimed %+v", got)
		}
	})
	t.Run("a crash keeps it", func(t *testing.T) {
		s := newStore(t)
		enqueueOne(t, s, "k", t0)
		claimBy(t, s, t0, "a")
		lapsed := t0.Add(constants.LeaseDuration)
		if got := claimBy(t, s, lapsed, "b"); len(got) != 0 {
			t.Fatal("b took a lapsed lease of a")
		}
		if got := claimBy(t, s, lapsed, "a"); len(got) != 1 || !got[0].Pinned {
			t.Fatalf("a claimed %+v", got)
		}
	})
	t.Run("a crash late in the window restarts it", func(t *testing.T) {
		s := newStore(t)
		id := enqueueOne(t, s, "k", t0)
		claimBy(t, s, t0, "a")
		if _, err := s.RecordAttempt(ctx, t0, id, retry, t0, time.Second, time.Time{}, true); err != nil {
			t.Fatal(err)
		}
		late := t0.Add(constants.PinWindow - time.Second)
		if got := claimBy(t, s, late, "a"); len(got) != 1 || !got[0].Pinned {
			t.Fatalf("a claimed %+v", got)
		}
		end := late.Add(constants.PinWindow)
		if got := claimBy(t, s, end.Add(-time.Millisecond), "b"); len(got) != 0 {
			t.Fatal("b took a message whose last send by a may have been accepted")
		}
		if due, err := s.HasDue(ctx, end, model.ChannelEmail, "b"); err != nil || !due {
			t.Fatalf("the pin has no end (%v)", err)
		}
		again := claimBy(t, s, end, "a")
		if len(again) != 1 || !again[0].Pinned {
			t.Fatalf("a claimed %+v, want it pinned: its crashed send may have been accepted", again)
		}
		if _, err := s.RecordAttempt(ctx, end, id, retry, end, time.Second, time.Time{}, true); err != nil {
			t.Fatal(err)
		}
		if got := claimBy(t, s, end.Add(constants.PinWindow-time.Millisecond), "b"); len(got) != 0 {
			t.Fatal("b took it inside the restarted window")
		}
	})
	t.Run("a provider that only times out loses it when the window ends", func(t *testing.T) {
		s := newStore(t)
		id := enqueueOne(t, s, "k", t0)
		for at := t0; at.Before(t0.Add(constants.PinWindow)); at = at.Add(50 * time.Second) {
			if got := claimBy(t, s, at, "a"); len(got) != 1 {
				t.Fatalf("a could not retry at %v", at)
			}
			if _, err := s.RecordAttempt(ctx, at, id, retry, at, time.Second, time.Time{}, true); err != nil {
				t.Fatal(err)
			}
		}
		if got := claimBy(t, s, t0.Add(constants.PinWindow), "b"); len(got) != 1 {
			t.Fatal("the retries kept it from b")
		}
	})
	t.Run("a refusal after an unclear send keeps it", func(t *testing.T) {
		s := newStore(t)
		l := model.Limits{PerMinute: 60, PerDay: 100}
		addProvider(t, s, "a", l)
		addProvider(t, s, "b", l)
		id := enqueueOne(t, s, "k", t0)
		claimBy(t, s, t0, "a")
		if _, err := s.RecordAttempt(ctx, t0, id, retry, t0, time.Second, time.Time{}, true); err != nil {
			t.Fatal(err)
		}
		if got := claimBy(t, s, now, "a"); len(got) != 1 {
			t.Fatal("a could not retry it")
		}
		refusal := provider.SendResult{Outcome: provider.Permanent, ErrorType: model.ErrProviderRejected}
		if moved, err := s.RecordAttempt(ctx, now, id, refusal, now, time.Second, time.Time{}, true); err != nil || !moved {
			t.Fatalf("moved %v (%v)", moved, err)
		}
		if got := claimBy(t, s, now, "b"); len(got) != 0 {
			t.Fatal("b took a message a may have sent")
		}
		if got := claimBy(t, s, t0.Add(constants.PinWindow), "b"); len(got) != 1 {
			t.Fatal("b could not take it after the window")
		}
	})
	t.Run("unclaim without a pin frees it", func(t *testing.T) {
		s := newStore(t)
		id := enqueueOne(t, s, "k", t0)
		claimBy(t, s, t0, "a")
		if err := s.Unclaim(ctx, t0, id, false); err != nil {
			t.Fatal(err)
		}
		if got := claimBy(t, s, t0, "b"); len(got) != 1 {
			t.Fatal("b could not take it")
		}
	})
}

// TestRefusedMessageMovesToTheNextProvider: only the last enabled provider's refusal fails the message.
func TestRefusedMessageMovesToTheNextProvider(t *testing.T) {
	s, ctx := newStore(t), context.Background()
	l := model.Limits{PerMinute: 60, PerDay: 100}
	addProvider(t, s, "a", l)
	addProvider(t, s, "b", l)
	off := addProvider(t, s, "off", l)
	off.Enabled, off.Credential = false, nil
	if err := s.UpdateProvider(ctx, t0, off); err != nil {
		t.Fatal(err)
	}
	refuse := func(id string, et model.ErrorType) bool {
		t.Helper()
		moved, err := s.RecordAttempt(ctx, t0, id, provider.SendResult{Outcome: provider.Permanent, ErrorType: et}, t0, time.Hour, time.Time{}, false)
		if err != nil {
			t.Fatal(err)
		}
		return moved
	}

	id := enqueueOne(t, s, "k", t0)
	claimBy(t, s, t0, "a")
	if !refuse(id, model.ErrSenderNotVerified) {
		t.Fatal("a's refusal did not move the message")
	}
	if n := count(t, s, `SELECT COUNT(*) FROM messages WHERE state='queued' AND next_attempt_at=? AND pinned_until IS NULL AND subject IS NOT NULL`, t0.UnixMilli()); n != 1 {
		t.Fatal("the message is not due at once for the next provider")
	}
	if got := claimBy(t, s, t0, "a"); len(got) != 0 {
		t.Fatal("a took it again")
	}
	if got := claimBy(t, s, t0, "b"); len(got) != 1 {
		t.Fatal("b could not take it")
	}
	if refuse(id, model.ErrProviderRejected) {
		t.Fatal("moved to a disabled provider or one that refused it")
	}
	if n := count(t, s, `SELECT COUNT(*) FROM messages WHERE state='failed' AND error_type='provider_rejected' AND subject IS NULL`); n != 1 {
		t.Fatal("the message outlived every provider's refusal")
	}
	_, attempts, err := s.GetMessage(ctx, id)
	if err != nil || len(attempts) != 2 || *attempts[0].Provider != "a" || *attempts[1].ProviderLabel != "L b" {
		t.Fatalf("attempts %+v (%v)", attempts, err)
	}

	// A recipient one provider calls invalid is invalid for all.
	wrong := enqueueOne(t, s, "k2", t0)
	claimBy(t, s, t0, "a")
	if refuse(wrong, model.ErrInvalidRecipient) {
		t.Fatal("an invalid recipient moved")
	}
	// The attempts' cap holds across providers.
	last := enqueueOne(t, s, "k3", t0)
	if _, err := s.w.Exec(`UPDATE messages SET attempts=? WHERE id=?`, constants.MaxAttempts-1, last); err != nil {
		t.Fatal(err)
	}
	claimBy(t, s, t0, "a")
	if refuse(last, model.ErrSenderNotVerified) {
		t.Fatal("moved past MaxAttempts")
	}
}

func TestMonthWindow(t *testing.T) {
	s, ctx := newStore(t), context.Background()
	limits := model.Limits{PerMinute: 60, PerMonth: 3}
	addProvider(t, s, "a", limits)
	reserve := func(at time.Time) (bool, time.Time, string) {
		t.Helper()
		ok, until, reason, err := s.ProviderReserve(ctx, at, model.ChannelEmail, "a", t0, limits)
		if err != nil {
			t.Fatal(err)
		}
		return ok, until, reason
	}
	// Three days of November, one before it.
	if ok, _, _ := reserve(time.Date(2026, 10, 31, 23, 59, 59, 0, time.UTC)); !ok {
		t.Fatal("october")
	}
	for _, day := range []int{1, 13, 30} {
		if ok, _, _ := reserve(time.Date(2026, 11, day, 0, 0, 0, 0, time.UTC)); !ok {
			t.Fatalf("day %d", day)
		}
	}
	last, december := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC), time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	if ok, until, reason := reserve(last); ok || reason != "window_month" || !until.Equal(december) {
		t.Fatalf("full month: ok=%v until=%v reason=%q", ok, until, reason)
	}
	ov, err := s.Overview(ctx, last)
	if err != nil {
		t.Fatal(err)
	}
	if e := ov.Providers[0]; e.Month != (WindowUsage{3, 3, december}) || e.Day.Limit != 0 || e.Day.Used != 1 || *e.PauseReason != "window_month" {
		t.Fatalf("overview %+v", e)
	}
	// A released slot is free again, and its pause ends.
	if err := s.ProviderRelease(ctx, last, model.ChannelEmail, "a"); err != nil {
		t.Fatal(err)
	}
	if ok, _, _ := reserve(last); !ok {
		t.Fatal("after a release")
	}
	if ok, _, _ := reserve(december); !ok {
		t.Fatal("december")
	}
}

// TestMonthSurvivesTheSweep: the sweep on a month's last instant keeps the days its usage is the sum of.
func TestMonthSurvivesTheSweep(t *testing.T) {
	s, ctx := newStore(t), context.Background()
	limits := model.Limits{PerMinute: 60, PerMonth: 1}
	if ok, _, _, err := s.ProviderReserve(ctx, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), model.ChannelEmail, "a", t0, limits); err != nil || !ok {
		t.Fatal(ok, err)
	}
	end := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)
	if _, err := s.Sweep(ctx, end); err != nil {
		t.Fatal(err)
	}
	if ok, _, reason, err := s.ProviderReserve(ctx, end, model.ChannelEmail, "a", t0, limits); err != nil || ok || reason != "window_month" {
		t.Fatalf("ok=%v reason=%q err=%v", ok, reason, err)
	}
	if _, err := s.Sweep(ctx, end.AddDate(0, 0, 3)); err != nil {
		t.Fatal(err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM rate_counters`); n != 0 {
		t.Fatalf("%d counters left", n)
	}
}

func TestBacklogAcrossProviders(t *testing.T) {
	s, ctx := newStore(t), context.Background()
	addProvider(t, s, "a", model.Limits{PerMinute: 60, PerDay: 100})
	addProvider(t, s, "b", model.Limits{PerMinute: 60, PerDay: 100})
	enqueueOne(t, s, "k", t0.Add(-time.Hour))
	pause := func(id string) {
		t.Helper()
		if err := s.PauseProvider(ctx, model.ChannelEmail, id, t0, t0.Add(time.Hour), "auth"); err != nil {
			t.Fatal(err)
		}
	}
	pause("a")
	if _, ok, err := s.Backlog(ctx, t0); err != nil || !ok {
		t.Fatalf("b can take it: ok=%v err=%v", ok, err)
	}
	pause("b")
	if _, ok, err := s.Backlog(ctx, t0); err != nil || ok {
		t.Fatalf("both paused: ok=%v err=%v", ok, err)
	}
}

func TestHoldQueued(t *testing.T) {
	s, ctx := newStore(t), context.Background()
	enqueueOne(t, s, "k", t0)
	if n, err := s.HoldQueued(ctx, model.ChannelSMS); err != nil || n != 0 {
		t.Fatalf("held %d of another channel (%v)", n, err)
	}
	if n, err := s.HoldQueued(ctx, model.ChannelEmail); err != nil || n != 1 {
		t.Fatalf("held %d (%v)", n, err)
	}
	ov, err := s.Overview(ctx, t0)
	if err != nil || ov.Providers[0].Provider != nil || ov.Providers[0].Held != 1 {
		t.Fatalf("overview %+v (%v)", ov, err)
	}
	if n, err := s.ReleaseHeld(ctx, model.ChannelEmail, "b"); err != nil || n != 1 {
		t.Fatalf("released %d (%v)", n, err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM messages WHERE provider='resend' AND hold_reason IS NULL`); n != 1 {
		t.Fatal("a release renamed the message's provider")
	}
}

// TestFailRefused: the provider a refused message waits for can be disabled or deleted; the message then fails.
func TestFailRefused(t *testing.T) {
	ctx := context.Background()
	l := model.Limits{PerMinute: 60, PerDay: 100}
	refusal := provider.SendResult{Outcome: provider.Permanent, ErrorType: model.ErrSenderNotVerified}
	setup := func(t *testing.T) (*Store, string) {
		s := newStore(t)
		addProvider(t, s, "a", l)
		addProvider(t, s, "b", l)
		id := enqueueOne(t, s, "refused", t0)
		claimBy(t, s, t0, "a")
		if moved, err := s.RecordAttempt(ctx, t0, id, refusal, t0, time.Second, time.Time{}, false); err != nil || !moved {
			t.Fatalf("moved %v (%v)", moved, err)
		}
		enqueueOne(t, s, "untried", t0)
		return s, id
	}
	fails := func(t *testing.T, s *Store, now time.Time, want int) {
		t.Helper()
		if n, err := s.FailRefused(ctx, now, model.ChannelEmail); err != nil || n != want {
			t.Fatalf("failed %d messages, want %d (%v)", n, want, err)
		}
	}

	t.Run("queued", func(t *testing.T) {
		s, id := setup(t)
		fails(t, s, t0, 0)
		if err := s.DeleteProvider(ctx, t0, model.ChannelEmail, "b"); err != nil {
			t.Fatal(err)
		}
		fails(t, s, t0, 1)
		if n := count(t, s, `SELECT COUNT(*) FROM messages WHERE id=? AND state='failed' AND error_type='sender_not_verified'
			AND final_at=? AND subject IS NULL AND body_text IS NULL AND attempts=1`, id, t0.UnixMilli()); n != 1 {
			t.Fatal("the refused message did not fail as it was refused")
		}
		if n := count(t, s, `SELECT COUNT(*) FROM messages WHERE state='queued' AND subject IS NOT NULL`); n != 1 {
			t.Fatal("a message nobody refused did not stay queued")
		}
	})
	t.Run("left by a crashed send", func(t *testing.T) {
		s, _ := setup(t)
		if got := claimBy(t, s, t0, "b"); len(got) != 1 {
			t.Fatal("b could not take it")
		}
		if err := s.DeleteProvider(ctx, t0, model.ChannelEmail, "b"); err != nil {
			t.Fatal(err)
		}
		fails(t, s, t0, 0)
		fails(t, s, t0.Add(constants.LeaseDuration), 1)
	})
	t.Run("held messages wait", func(t *testing.T) {
		s, _ := setup(t)
		for _, id := range []string{"a", "b"} {
			if err := s.DeleteProvider(ctx, t0, model.ChannelEmail, id); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.HoldQueued(ctx, model.ChannelEmail); err != nil {
			t.Fatal(err)
		}
		fails(t, s, t0, 0)
	})
}

// TestChangedProvider: what a caller read before a change neither sends nor pauses, however quick the change was.
func TestChangedProvider(t *testing.T) {
	ctx := context.Background()
	change := map[string]func(*Store, Provider) error{
		"saved":    func(s *Store, p Provider) error { return s.UpdateProvider(ctx, t0, p) },
		"disabled": func(s *Store, p Provider) error { p.Enabled = false; return s.UpdateProvider(ctx, t0, p) },
		"deleted":  func(s *Store, p Provider) error { return s.DeleteProvider(ctx, t0, p.Channel, p.ID) },
	}
	for name, do := range change {
		t.Run(name, func(t *testing.T) {
			s := newStore(t)
			p := addProvider(t, s, "a", model.Limits{PerMinute: 1, PerDay: 1})
			for range 2 {
				if _, _, _, err := s.ProviderReserve(ctx, t0, p.Channel, p.ID, t0, p.Limits); err != nil {
					t.Fatal(err)
				}
			}
			p.Limits = model.Limits{PerMinute: 100, PerDay: 100}
			if err := do(s, p); err != nil {
				t.Fatal(err)
			}
			if ok, _, reason, err := s.ProviderReserve(ctx, t0, p.Channel, p.ID, t0, model.Limits{PerMinute: 1, PerDay: 1}); err != nil || ok || reason != "changed" {
				t.Fatalf("reserved with the old settings: %v %q (%v)", ok, reason, err)
			}
			if err := s.PauseProvider(ctx, p.Channel, p.ID, t0, t0.Add(time.Hour), "auth"); err != nil {
				t.Fatal(err)
			}
			if n := count(t, s, `SELECT COUNT(*) FROM provider_pauses`); n != 0 {
				t.Fatal("an answer to the old settings paused the new ones")
			}
			now, err := s.FindProvider(ctx, p.Channel, p.ID)
			if name == "deleted" {
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if ok, _, _, err := s.ProviderReserve(ctx, t0, p.Channel, p.ID, now.UpdatedAt, now.Limits); err != nil || !ok {
				t.Fatalf("the new settings do not send (%v)", err)
			}
		})
	}
}
