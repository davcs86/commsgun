package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
)

var ErrNotSending = errors.New("store: message is not in state sending")

const clearBodies = `subject=NULL, body_text=NULL, body_html=NULL, reply_to=NULL, sms_body=NULL`

const messageCols = `id, request_id, app, channel, recipient, sender, state, hold_reason, attempts, error_type,
	provider, provider_message_id, body_bytes, created_at, sent_at, final_at, expires_at, next_attempt_at,
	subject, body_text, body_html, reply_to, sms_body`

// ClaimedMessage is a leased message. Pinned says an earlier send through this provider ended unclear.
type ClaimedMessage struct {
	model.Message
	Body   provider.Body
	Pinned bool
}

// takeable are the messages a provider may take: neither pinned to another one nor already refused by it. A lapsed
// lease is a send whose end is unknown: it holds the message for PinWindow from that send, whatever its pin says.
const takeable = `channel=? AND (provider=? OR ((pinned_until IS NULL OR pinned_until<=?) AND (state<>? OR locked_until<=?)))
	AND NOT EXISTS (SELECT 1 FROM attempts a WHERE a.message_id=messages.id AND a.provider=? AND a.outcome=?)`

func takeableArgs(nowMS int64, channel model.Channel, instance string) []any {
	const pastLease = constants.PinWindow - constants.LeaseDuration
	return []any{channel, instance, nowMS, model.StateSending, nowMS - pastLease.Milliseconds(), instance, model.OutcomePermanent}
}

const dueWhere = `((state=? AND hold_reason IS NULL AND next_attempt_at<=? AND (locked_until IS NULL OR locked_until<=?))
	OR (state=? AND locked_until<=?)) AND ` + takeable

func dueArgs(nowMS int64, channel model.Channel, instance string) []any {
	return append([]any{model.StateQueued, nowMS, nowMS, model.StateSending, nowMS}, takeableArgs(nowMS, channel, instance)...)
}

// HasDue reports, from the read pool, whether ClaimDue would find work; it never writes.
func (s *Store) HasDue(ctx context.Context, now time.Time, channel model.Channel, instance string) (bool, error) {
	var due bool
	err := s.r.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM messages WHERE `+dueWhere+`)`,
		dueArgs(now.UTC().UnixMilli(), channel, instance)...).Scan(&due)
	return due, translate(err)
}

// ClaimDue leases up to limit due messages the provider may take, oldest next_attempt_at first, and gives it the last
// turn. It pins each to the provider before the send, so a crash cannot hand an unclear send to another provider. A
// retry does not extend the pin, or a provider that only times out would keep the message through all its attempts.
func (s *Store) ClaimDue(ctx context.Context, now time.Time, limit int, channel model.Channel, instance string) (out []ClaimedMessage, err error) {
	if limit <= 0 {
		return nil, nil
	}
	nowMS := now.UTC().UnixMilli()
	tx, err := s.w.BeginTx(ctx, nil)
	if err != nil {
		return nil, translate(err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
			err = translate(err)
		}
	}()

	rows, err := tx.QueryContext(ctx,
		`SELECT id, provider IS ? AND (state=? OR COALESCE(pinned_until>?, 0)) FROM messages WHERE `+dueWhere+` ORDER BY next_attempt_at, rowid LIMIT ?`,
		append(append([]any{instance, model.StateSending, nowMS}, dueArgs(nowMS, channel, instance)...), limit)...)
	if err != nil {
		return nil, err
	}
	type due struct {
		id     string
		pinned bool
	}
	var found []due
	for rows.Next() {
		var d due
		if err = rows.Scan(&d.id, &d.pinned); err != nil {
			rows.Close()
			return nil, err
		}
		found = append(found, d)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}

	lease, pin := now.UTC().Add(constants.LeaseDuration).UnixMilli(), now.UTC().Add(constants.PinWindow).UnixMilli()
	for _, d := range found {
		var m ClaimedMessage
		if m, err = scanClaimed(tx.QueryRowContext(ctx,
			`UPDATE messages SET state=?, locked_until=?, updated_at=?, provider=?,
			 pinned_until=CASE WHEN ? AND state=? THEN pinned_until ELSE ? END WHERE id=? RETURNING `+messageCols,
			model.StateSending, lease, nowMS, instance, d.pinned, model.StateQueued, pin, d.id)); err != nil {
			return nil, err
		}
		m.Pinned = d.pinned
		out = append(out, m)
	}
	if len(out) > 0 {
		if _, err = tx.ExecContext(ctx, `UPDATE providers SET turn=(SELECT MAX(turn)+1 FROM providers) WHERE channel=? AND id=?`,
			channel, instance); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

// changedSince matches a provider that was saved, disabled or deleted after the caller read it: revision is the
// UpdatedAt it read, and with it the limits and the credential it holds.
const changedSince = `EXISTS (SELECT 1 FROM providers WHERE channel=? AND id=? AND updated_at<>?)`

// ProviderReserve takes one slot in the provider's minute, day and month windows unless it is paused, full or changed
// since revision; a full window is recorded as a pause until it turns over.
func (s *Store) ProviderReserve(ctx context.Context, now time.Time, channel model.Channel, instance string, revision time.Time, limits model.Limits) (ok bool, until time.Time, reason string, err error) {
	scope := providerScope(channel, instance)
	now = now.UTC()
	tx, err := s.w.BeginTx(ctx, nil)
	if err != nil {
		return false, until, "", translate(err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
			err = translate(err)
		}
	}()

	var changed bool
	if err = tx.QueryRowContext(ctx, `SELECT `+changedSince, channel, instance, revision.UnixMilli()).Scan(&changed); err != nil {
		return false, until, "", err
	}
	if changed {
		return false, until, "changed", tx.Commit()
	}

	var pauseUntil int64
	var pauseReason string
	switch err = tx.QueryRowContext(ctx, `SELECT until, reason FROM provider_pauses WHERE provider=?`, scope).
		Scan(&pauseUntil, &pauseReason); {
	case err == nil:
		if pauseUntil > now.UnixMilli() {
			return false, time.UnixMilli(pauseUntil).UTC(), "pause:" + pauseReason, tx.Commit()
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM provider_pauses WHERE provider=?`, scope); err != nil {
			return false, until, "", err
		}
	case !errors.Is(err, sql.ErrNoRows):
		return false, until, "", err
	}

	blocked, err := fullMonth(ctx, tx, scope, now, limits.PerMonth)
	if err == nil && blocked == nil {
		blocked, err = reserveWindows(ctx, tx, scope, windowsAt(now, limits.PerMinute, limits.PerDay), 1)
	}
	if err != nil {
		return false, until, "", err
	}
	if blocked != nil {
		reason = windowPauseReason(blocked.kind)
		if err = upsertPause(ctx, tx, scope, blocked.reset, reason); err != nil {
			return false, until, "", err
		}
		return false, blocked.reset, reason, tx.Commit()
	}
	if err = tx.Commit(); err != nil {
		return false, until, "", err
	}
	return true, time.Time{}, "", nil
}

// ProviderRelease undoes one reservation; now must be the time passed to ProviderReserve.
func (s *Store) ProviderRelease(ctx context.Context, now time.Time, channel model.Channel, instance string) error {
	tx, err := s.w.BeginTx(ctx, nil)
	if err != nil {
		return translate(err)
	}
	defer tx.Rollback()
	for _, w := range windowsAt(now, 0, 0) {
		if _, err := tx.ExecContext(ctx,
			`UPDATE rate_counters SET count = count - 1 WHERE scope=? AND window_kind=? AND window_start=? AND count > 0`,
			providerScope(channel, instance), w.kind, w.start.UnixMilli()); err != nil {
			return translate(err)
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM provider_pauses WHERE provider=? AND reason IN (?,?,?)`,
		append([]any{providerScope(channel, instance)}, windowPauses()...)...); err != nil {
		return translate(err)
	}
	return translate(tx.Commit())
}

// ClearWindowPauses drops every pause written for a full window, so changed limits apply at startup.
func (s *Store) ClearWindowPauses(ctx context.Context) error {
	_, err := s.w.ExecContext(ctx, `DELETE FROM provider_pauses WHERE reason IN (?,?,?)`, windowPauses()...)
	return translate(err)
}

func windowPauseReason(kind string) string { return "window_" + kind }

func windowPauses() []any {
	return []any{windowPauseReason(windowMinute), windowPauseReason(windowDay), windowPauseReason(windowMonth)}
}

// PauseProvider pauses a provider for what it answered, unless it changed since revision: the answer was to its old
// settings.
func (s *Store) PauseProvider(ctx context.Context, channel model.Channel, instance string, revision, until time.Time, reason string) error {
	tx, err := s.w.BeginTx(ctx, nil)
	if err != nil {
		return translate(err)
	}
	defer tx.Rollback()
	var changed bool
	if err := tx.QueryRowContext(ctx, `SELECT `+changedSince, channel, instance, revision.UnixMilli()).Scan(&changed); err != nil {
		return translate(err)
	}
	if !changed {
		if err := upsertPause(ctx, tx, providerScope(channel, instance), until, reason); err != nil {
			return translate(err)
		}
	}
	return translate(tx.Commit())
}

// upsertPause writes the one pause row of scope.
func upsertPause(ctx context.Context, tx *sql.Tx, scope string, until time.Time, reason string) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO provider_pauses(provider, until, reason) VALUES (?,?,?)
		 ON CONFLICT(provider) DO UPDATE SET until=excluded.until, reason=excluded.reason`,
		scope, until.UnixMilli(), reason)
	return err
}

// RecordAttempt writes r and its transition; the row must be in state sending. keepPin leaves a retry to its provider
// until the pin ends. moved: its provider refused the message, which is due for one that has not, after any older pin.
func (s *Store) RecordAttempt(ctx context.Context, now time.Time, id string, r provider.SendResult, started time.Time, backoff time.Duration, firstPoll time.Time, keepPin bool) (moved bool, err error) {
	nowMS := now.UTC().UnixMilli()
	tx, err := s.w.BeginTx(ctx, nil)
	if err != nil {
		return false, translate(err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
			moved, err = false, translate(err)
		}
	}()

	var state model.State
	var attempts int
	var channel model.Channel
	var instance sql.NullString
	if err = tx.QueryRowContext(ctx, `SELECT state, attempts, channel, provider FROM messages WHERE id=?`, id).
		Scan(&state, &attempts, &channel, &instance); err != nil {
		return false, err
	}
	if state != model.StateSending {
		return false, ErrNotSending
	}
	n := attempts + 1
	if r.Outcome != provider.Accepted && r.ErrorType == "" {
		r.ErrorType = model.ErrUnknown
	}

	requeue := func(at time.Time, keepPin bool) error {
		_, err := tx.ExecContext(ctx,
			`UPDATE messages SET state=?, attempts=?, next_attempt_at=?, locked_until=NULL, updated_at=?,
			 pinned_until=CASE WHEN ? THEN pinned_until END WHERE id=?`,
			model.StateQueued, n, at.UTC().UnixMilli(), nowMS, keepPin, id)
		return err
	}

	var outcome model.Outcome
	switch r.Outcome {
	case provider.Accepted:
		outcome = model.OutcomeAccepted
		var poll any
		if !firstPoll.IsZero() {
			poll = firstPoll.UTC().UnixMilli()
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE messages SET state=?, attempts=?, sent_at=?, provider_message_id=?, next_poll_at=?, locked_until=NULL, updated_at=?, `+clearBodies+` WHERE id=?`,
			model.StateSent, n, nowMS, r.ProviderID, poll, nowMS, id)
	case provider.Retryable:
		outcome = model.OutcomeRetryable
		if n >= constants.MaxAttempts {
			err = failTx(ctx, tx, id, n, r.ErrorType, nowMS)
		} else {
			err = requeue(now.Add(backoff), keepPin)
		}
	case provider.Permanent:
		outcome = model.OutcomePermanent
		if r.ErrorType != model.ErrInvalidRecipient && n < constants.MaxAttempts {
			if moved, err = anotherProvider(ctx, tx, id, channel, instance.String); err != nil {
				return false, err
			}
		}
		if moved {
			err = requeue(now, keepPin)
		} else {
			err = failTx(ctx, tx, id, n, r.ErrorType, nowMS)
		}
	default:
		return false, fmt.Errorf("store: cannot record outcome %d", r.Outcome)
	}
	if err != nil {
		return false, err
	}

	var status any
	if r.Status != 0 {
		status = r.Status
	}
	if _, err = tx.ExecContext(ctx,
		`INSERT INTO attempts(message_id, n, started_at, duration_ms, outcome, error_type, provider_status, provider_error, message, provider)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		id, n, started.UTC().UnixMilli(), nowMS-started.UTC().UnixMilli(), outcome,
		nullIfEmpty(string(r.ErrorType)), status, nullIfEmpty(r.ProviderError), r.Message, instance); err != nil {
		return false, err
	}
	return moved, tx.Commit()
}

// anotherProvider reports whether an enabled provider other than instance has not refused the message.
func anotherProvider(ctx context.Context, tx *sql.Tx, id string, channel model.Channel, instance string) (ok bool, err error) {
	err = tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM providers p
		WHERE p.deleted_at IS NULL AND p.enabled=1 AND p.channel=? AND p.id<>?
		AND NOT EXISTS (SELECT 1 FROM attempts a WHERE a.message_id=? AND a.provider=p.id AND a.outcome=?))`,
		channel, instance, id, model.OutcomePermanent).Scan(&ok)
	return ok, err
}

// FailRefused fails the waiting messages of channel that every enabled provider has refused, with the last refusal's
// error type: the provider that had not refused them was disabled or deleted. The channel must have an enabled one.
func (s *Store) FailRefused(ctx context.Context, now time.Time, channel model.Channel) (int, error) {
	nowMS := now.UTC().UnixMilli()
	res, err := s.w.ExecContext(ctx,
		`UPDATE messages SET state=?, final_at=?, locked_until=NULL, updated_at=?, `+clearBodies+`,
		 error_type=(SELECT a.error_type FROM attempts a WHERE a.message_id=messages.id AND a.outcome=? ORDER BY a.n DESC LIMIT 1)
		 WHERE ((state=? AND hold_reason IS NULL) OR (state=? AND locked_until<=?)) AND channel=? AND attempts>0
		 AND EXISTS (SELECT 1 FROM attempts a WHERE a.message_id=messages.id AND a.outcome=?)
		 AND NOT EXISTS (SELECT 1 FROM providers p WHERE p.deleted_at IS NULL AND p.enabled=1 AND p.channel=messages.channel
			AND NOT EXISTS (SELECT 1 FROM attempts a WHERE a.message_id=messages.id AND a.provider=p.id AND a.outcome=?))`,
		model.StateFailed, nowMS, nowMS, model.OutcomePermanent, model.StateQueued, model.StateSending, nowMS, channel,
		model.OutcomePermanent, model.OutcomePermanent)
	if err != nil {
		return 0, translate(err)
	}
	n, err := res.RowsAffected()
	return int(n), translate(err)
}

func failTx(ctx context.Context, tx *sql.Tx, id string, n int, et model.ErrorType, nowMS int64) error {
	_, err := tx.ExecContext(ctx,
		`UPDATE messages SET state=?, attempts=?, error_type=?, final_at=?, locked_until=NULL, updated_at=?, `+clearBodies+` WHERE id=?`,
		model.StateFailed, n, nullIfEmpty(string(et)), nowMS, nowMS, id)
	return err
}

// Unclaim returns a sending message to the queue without consuming an attempt; keepPin is RecordAttempt's.
func (s *Store) Unclaim(ctx context.Context, now time.Time, id string, keepPin bool) error {
	res, err := s.w.ExecContext(ctx,
		`UPDATE messages SET state=?, locked_until=NULL, updated_at=?, pinned_until=CASE WHEN ? THEN pinned_until END
		 WHERE id=? AND state=?`,
		model.StateQueued, now.UTC().UnixMilli(), keepPin, id, model.StateSending)
	return affectedOne(res, err)
}

// SendDeadline is the instant from which a message may no longer be handed to a provider.
func SendDeadline(createdAt, expiresAt time.Time) time.Time {
	limit := createdAt.Add(constants.MaxSendWindow - constants.IdempotencySafetyMargin)
	if expiresAt.Before(limit) {
		return expiresAt
	}
	return limit
}

// ExpireDue expires messages past their send deadline that are queued or held by a dead lease.
func (s *Store) ExpireDue(ctx context.Context, now time.Time) (int, error) {
	nowMS := now.UTC().UnixMilli()
	createdCutoff := now.UTC().Add(-(constants.MaxSendWindow - constants.IdempotencySafetyMargin)).UnixMilli()
	res, err := s.w.ExecContext(ctx,
		`UPDATE messages SET state=?, error_type=?, final_at=?, locked_until=NULL, updated_at=?, `+clearBodies+`
		 WHERE (expires_at<=? OR created_at<=?) AND (state=? OR (state=? AND locked_until<=?))`,
		model.StateExpired, model.ErrExpired, nowMS, nowMS, nowMS, createdCutoff, model.StateQueued, model.StateSending, nowMS)
	if err != nil {
		return 0, translate(err)
	}
	n, err := res.RowsAffected()
	return int(n), translate(err)
}

// ExpireClaimed expires a claimed (sending) message instead of sending it.
func (s *Store) ExpireClaimed(ctx context.Context, now time.Time, id string) error {
	nowMS := now.UTC().UnixMilli()
	res, err := s.w.ExecContext(ctx,
		`UPDATE messages SET state=?, error_type=?, final_at=?, locked_until=NULL, updated_at=?, `+clearBodies+`
		 WHERE id=? AND state=?`,
		model.StateExpired, model.ErrExpired, nowMS, nowMS, id, model.StateSending)
	return affectedOne(res, err)
}

// ReleaseHeld lets queued messages of channel held for no_provider be sent; instance is the provider next in turn.
func (s *Store) ReleaseHeld(ctx context.Context, channel model.Channel, instance string) (int, error) {
	return s.changeHold(ctx, `UPDATE messages SET provider=COALESCE(provider, ?), hold_reason=NULL
		WHERE state=? AND channel=? AND hold_reason=?`, instance, model.StateQueued, channel, holdNoProv)
}

// HoldQueued holds a channel's queued messages for no_provider, once it has no enabled provider.
func (s *Store) HoldQueued(ctx context.Context, channel model.Channel) (int, error) {
	return s.changeHold(ctx, `UPDATE messages SET hold_reason=? WHERE state=? AND channel=? AND hold_reason IS NULL`,
		holdNoProv, model.StateQueued, channel)
}

func (s *Store) changeHold(ctx context.Context, q string, args ...any) (int, error) {
	res, err := s.w.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, translate(err)
	}
	n, err := res.RowsAffected()
	return int(n), translate(err)
}

func affectedOne(res sql.Result, err error) error {
	if err != nil {
		return translate(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return translate(err)
	}
	if n != 1 {
		return ErrNotSending
	}
	return nil
}

func providerScope(channel model.Channel, instance string) string {
	return fmt.Sprintf("provider:%s:%s", channel, instance)
}

type rowScanner interface{ Scan(dest ...any) error }

func scanClaimed(row rowScanner) (ClaimedMessage, error) {
	var m ClaimedMessage
	var hold, errType, prov, provID, subject, text, html, replyTo, sms sql.NullString
	var created, expires int64
	var sent, final, next sql.NullInt64
	if err := row.Scan(&m.ID, &m.RequestID, &m.App, &m.Channel, &m.Recipient, &m.Sender, &m.State, &hold,
		&m.Attempts, &errType, &prov, &provID, &m.BodyBytes, &created, &sent, &final, &expires, &next,
		&subject, &text, &html, &replyTo, &sms); err != nil {
		return m, err
	}
	m.HoldReason = strPtr(hold)
	if errType.Valid {
		et := model.ErrorType(errType.String)
		m.ErrorType = &et
	}
	m.Provider, m.ProviderMessageID = strPtr(prov), strPtr(provID)
	m.CreatedAt, m.ExpiresAt = time.UnixMilli(created).UTC(), time.UnixMilli(expires).UTC()
	m.SentAt, m.FinalAt, m.NextAttemptAt = timePtr(sent), timePtr(final), timePtr(next)
	m.Body = provider.Body{Subject: subject.String, Text: text.String, HTML: html.String, ReplyTo: replyTo.String, SMSBody: sms.String}
	return m, nil
}

func strPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	return &v.String
}

func timePtr(v sql.NullInt64) *time.Time {
	if !v.Valid {
		return nil
	}
	t := time.UnixMilli(v.Int64).UTC()
	return &t
}
