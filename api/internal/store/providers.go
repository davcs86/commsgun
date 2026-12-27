package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"modernc.org/sqlite"

	"github.com/davcs86/commsgun/api/internal/model"
)

// ErrLabelTaken: another provider of the channel has the label, ignoring ASCII case.
var ErrLabelTaken = errors.New("store: provider label taken")

// Provider is a provider that is not deleted. Credential is sealed; nil when its type has none.
type Provider struct {
	Channel                         model.Channel
	ID, Type, Label, Domain, Region string
	Credential                      []byte
	Limits                          model.Limits
	Enabled                         bool
	CreatedAt, UpdatedAt            time.Time
}

const providerCols = `channel, id, type, label, domain, region, credential, per_minute, per_day, per_month, enabled, created_at, updated_at`

func scanProvider(row rowScanner) (Provider, error) {
	var p Provider
	var perDay, perMonth sql.NullInt64
	var created, updated int64
	err := row.Scan(&p.Channel, &p.ID, &p.Type, &p.Label, &p.Domain, &p.Region, &p.Credential, &p.Limits.PerMinute,
		&perDay, &perMonth, &p.Enabled, &created, &updated)
	p.Limits.PerDay, p.Limits.PerMonth = int(perDay.Int64), int(perMonth.Int64)
	p.CreatedAt, p.UpdatedAt = time.UnixMilli(created).UTC(), time.UnixMilli(updated).UTC()
	return p, err
}

func queryProviders(ctx context.Context, qr querier, where string, args ...any) ([]Provider, error) {
	rows, err := qr.QueryContext(ctx, `SELECT `+providerCols+` FROM providers WHERE deleted_at IS NULL AND `+where, args...)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	var out []Provider
	for rows.Next() {
		p, err := scanProvider(rows)
		if err != nil {
			return nil, translate(err)
		}
		out = append(out, p)
	}
	return out, translate(rows.Err())
}

// Providers lists every provider, by channel and then age.
func (s *Store) Providers(ctx context.Context) ([]Provider, error) {
	return queryProviders(ctx, s.r, `1=1 ORDER BY channel, created_at, id`)
}

// EnabledProviders lists a channel's enabled providers, longest without a turn first.
func (s *Store) EnabledProviders(ctx context.Context, channel model.Channel) ([]Provider, error) {
	return queryProviders(ctx, s.r, `enabled=1 AND channel=? ORDER BY turn, id`, channel)
}

// NextProvider is the id of the channel's enabled provider longest without a turn, "" when it has none.
func (s *Store) NextProvider(ctx context.Context, channel model.Channel) (string, error) {
	var id string
	err := s.r.QueryRowContext(ctx, `SELECT id FROM providers
		WHERE deleted_at IS NULL AND enabled=1 AND channel=? ORDER BY turn, id LIMIT 1`, channel).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, translate(err)
}

// FindProvider returns one provider, or ErrNotFound when there is none or it is deleted.
func (s *Store) FindProvider(ctx context.Context, channel model.Channel, id string) (Provider, error) {
	p, err := scanProvider(s.r.QueryRowContext(ctx,
		`SELECT `+providerCols+` FROM providers WHERE deleted_at IS NULL AND channel=? AND id=?`, channel, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Provider{}, ErrNotFound
	}
	return p, translate(err)
}

const insertProvider = `INSERT INTO providers(channel, id, type, label, domain, region, credential, per_minute, per_day,
	per_month, enabled, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`

func insertArgs(now time.Time, p Provider) []any {
	ms := now.UTC().UnixMilli()
	return []any{p.Channel, p.ID, p.Type, p.Label, p.Domain, p.Region, nullIfNone(p.Credential), p.Limits.PerMinute,
		nullIfZero(p.Limits.PerDay), nullIfZero(p.Limits.PerMonth), p.Enabled, ms, ms}
}

// ImportProvider adds p unless its id was ever used on its channel, also by a deleted provider.
func (s *Store) ImportProvider(ctx context.Context, now time.Time, p Provider) (added bool, err error) {
	res, err := s.w.ExecContext(ctx, insertProvider+` ON CONFLICT DO NOTHING`, insertArgs(now, p)...)
	if err != nil {
		return false, translate(err)
	}
	n, err := res.RowsAffected()
	return n == 1, translate(err)
}

// CreateProvider adds p; its turn comes first.
func (s *Store) CreateProvider(ctx context.Context, now time.Time, p Provider) error {
	_, err := s.w.ExecContext(ctx, insertProvider, insertArgs(now, p)...)
	return labelTaken(err)
}

// UpdateProvider writes p's label, domain, region, limits and enabled, and its credential unless that is nil. It ends
// any pause: a provider that still refuses is paused again by its next answer.
func (s *Store) UpdateProvider(ctx context.Context, now time.Time, p Provider) error {
	return s.changeProvider(ctx, p.Channel, p.ID, `label=?, domain=?, region=?, credential=COALESCE(?, credential),
		per_minute=?, per_day=?, per_month=?, enabled=?`, now,
		p.Label, p.Domain, p.Region, nullIfNone(p.Credential), p.Limits.PerMinute, nullIfZero(p.Limits.PerDay),
		nullIfZero(p.Limits.PerMonth), p.Enabled)
}

// DeleteProvider erases the credential and keeps the row, so old messages keep the label and the id is not used again.
func (s *Store) DeleteProvider(ctx context.Context, now time.Time, channel model.Channel, id string) error {
	return s.changeProvider(ctx, channel, id, `credential=NULL, enabled=0, deleted_at=?`, now, now.UTC().UnixMilli())
}

// changeProvider always moves updated_at on, also twice in a millisecond: it is the row's revision (changedSince).
func (s *Store) changeProvider(ctx context.Context, channel model.Channel, id, set string, now time.Time, args ...any) error {
	tx, err := s.w.BeginTx(ctx, nil)
	if err != nil {
		return translate(err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE providers SET `+set+`, updated_at=MAX(?, updated_at+1)
		WHERE deleted_at IS NULL AND channel=? AND id=?`, append(args, now.UTC().UnixMilli(), channel, id)...)
	if err != nil {
		return labelTaken(err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return translate(err)
	} else if n != 1 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM provider_pauses WHERE provider=?`, providerScope(channel, id)); err != nil {
		return translate(err)
	}
	return translate(tx.Commit())
}

func labelTaken(err error) error {
	var se *sqlite.Error
	if errors.As(err, &se) && se.Code() == sqliteConstraintUnique {
		return ErrLabelTaken
	}
	return translate(err)
}

func nullIfZero(n int) any {
	if n == 0 {
		return nil
	}
	return n
}

func nullIfNone(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return b
}
