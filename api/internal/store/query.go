package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
)

// Ping checks that the read pool answers within constants.PingTimeout.
func (s *Store) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, constants.PingTimeout)
	defer cancel()
	var one int
	return translate(s.r.QueryRowContext(ctx, `SELECT 1`).Scan(&one))
}

// Backlog returns when the oldest dispatchable message became due: queued, not held, and takeable by an enabled
// provider that is unpaused and under every window limit.
func (s *Store) Backlog(ctx context.Context, now time.Time) (oldest time.Time, ok bool, err error) {
	now = now.UTC()
	nowMS := now.UnixMilli()
	tx, err := s.r.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return time.Time{}, false, translate(err)
	}
	defer tx.Rollback()
	providers, err := queryProviders(ctx, tx, `enabled=1`)
	if err != nil {
		return time.Time{}, false, err
	}
	for _, p := range providers {
		use, err := usageOf(ctx, tx, now, p)
		if err != nil {
			return time.Time{}, false, err
		}
		if use.PausedUntil != nil || use.full() {
			continue
		}
		var due sql.NullInt64
		if err := tx.QueryRowContext(ctx,
			`SELECT MIN(next_attempt_at) FROM messages WHERE state=? AND hold_reason IS NULL AND next_attempt_at<=? AND `+takeable,
			append([]any{model.StateQueued, nowMS}, takeableArgs(nowMS, p.Channel, p.ID)...)...).Scan(&due); err != nil {
			return time.Time{}, false, translate(err)
		}
		if due.Valid {
			if t := time.UnixMilli(due.Int64).UTC(); !ok || t.Before(oldest) {
				oldest, ok = t, true
			}
		}
	}
	return oldest, ok, nil
}

// providerUsage is a provider's use of its windows and its pause, if any.
type providerUsage struct {
	Minute      Usage
	Day, Month  WindowUsage
	PausedUntil *time.Time
	PauseReason *string
}

func (u providerUsage) full() bool {
	over := func(used, limit int) bool { return limit > 0 && used >= limit }
	return over(u.Minute.Used, u.Minute.Limit) || over(u.Day.Used, u.Day.Limit) || over(u.Month.Used, u.Month.Limit)
}

func usageOf(ctx context.Context, tx *sql.Tx, now time.Time, p Provider) (u providerUsage, err error) {
	scope := providerScope(p.Channel, p.ID)
	for _, w := range windowsAt(now, p.Limits.PerMinute, p.Limits.PerDay) {
		var used int
		if err := tx.QueryRowContext(ctx, `SELECT count FROM rate_counters WHERE scope=? AND window_kind=? AND window_start=?`,
			scope, w.kind, w.start.UnixMilli()).Scan(&used); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return u, translate(err)
		}
		if w.kind == windowMinute {
			u.Minute = Usage{used, w.limit}
		} else {
			u.Day = WindowUsage{used, w.limit, w.reset}
		}
	}
	m := monthAt(now, p.Limits.PerMonth)
	used, err := monthUsed(ctx, tx, scope, m)
	if err != nil {
		return u, translate(err)
	}
	u.Month = WindowUsage{used, m.limit, m.reset}
	var until int64
	var reason string
	switch err := tx.QueryRowContext(ctx, `SELECT until, reason FROM provider_pauses WHERE provider=? AND until>?`,
		scope, now.UnixMilli()).Scan(&until, &reason); {
	case err == nil:
		t := time.UnixMilli(until).UTC()
		u.PausedUntil, u.PauseReason = &t, &reason
	case !errors.Is(err, sql.ErrNoRows):
		return u, translate(err)
	}
	return u, nil
}
