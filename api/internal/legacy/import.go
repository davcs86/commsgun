// Package legacy holds commsgun's one-time import from the database it replaces; serve runs it when IMPORT_FROM
// is set.
package legacy

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/davcs86/homelab-tenant-kit/go/importer"

	"github.com/davcs86/commsgun/api/internal/model"
)

// schemaVersion is the only legacy schema_version imported (store/migrations/0002_accounts.sql).
const schemaVersion = 2

// column is one legacy column and the storage classes (typeof) it may hold; the tables are not STRICT.
type column struct{ name, types string }

// table is one legacy table read in key order; key names the columns that identify a row in a problem.
type table struct {
	name string
	cols []column
	key  []string
	// rules are the row's value checks, run once its types hold.
	rules func(v []any) []string
}

func (t table) list() string {
	names := make([]string, len(t.cols))
	for i, c := range t.cols {
		names[i] = c.name
	}
	return strings.Join(names, ", ")
}

// carried are the tables Import copies row for row (data path, phase5a-kit-v1.3.md:349-355).
var carried = []table{
	{
		name: "requests",
		cols: []column{{"id", "text"}, {"app", "text"}, {"idempotency_key", "text"}, {"body_hash", "blob"}, {"created_at", "integer"}},
		key:  []string{"id"},
		rules: func(v []any) []string {
			if len(v[3].([]byte)) != sha256.Size {
				return []string{"body_hash"}
			}
			return nil
		},
	},
	{
		name: "messages",
		cols: []column{
			{"id", "text"}, {"request_id", "text"}, {"app", "text"}, {"channel", "text"}, {"recipient", "text"},
			{"sender", "text"}, {"state", "text"}, {"hold_reason", "text null"}, {"attempts", "integer"},
			{"error_type", "text null"}, {"provider", "text null"}, {"provider_message_id", "text null"},
			{"subject", "text null"}, {"body_text", "text null"}, {"body_html", "text null"}, {"reply_to", "text null"},
			{"sms_body", "text null"}, {"body_bytes", "integer"}, {"created_at", "integer"}, {"updated_at", "integer"},
			{"sent_at", "integer null"}, {"final_at", "integer null"}, {"expires_at", "integer"},
			{"next_attempt_at", "integer null"}, {"locked_until", "integer null"}, {"next_poll_at", "integer null"},
			{"poll_count", "integer"}, {"source_ip", "text"},
		},
		key: []string{"id"},
		rules: func(v []any) []string {
			var codes []string
			if !model.State(v[6].(string)).Valid() {
				codes = append(codes, "state")
			}
			if !model.Channel(v[3].(string)).Valid() {
				codes = append(codes, "channel")
			}
			return codes
		},
	},
	{
		name: "attempts",
		cols: []column{
			{"message_id", "text"}, {"n", "integer"}, {"started_at", "integer"}, {"duration_ms", "integer"},
			{"outcome", "text"}, {"error_type", "text null"}, {"provider_status", "integer null"},
			{"provider_error", "text null"}, {"message", "text"},
		},
		key: []string{"message_id", "n"},
	},
	{
		name: "rate_counters",
		cols: []column{{"scope", "text"}, {"window_kind", "text"}, {"window_start", "integer"}, {"count", "integer"}},
		key:  []string{"scope", "window_kind", "window_start"},
	},
	{
		name: "provider_pauses",
		cols: []column{{"provider", "text"}, {"until", "integer"}, {"reason", "text"}},
		key:  []string{"provider"},
	},
}

// users and identities go to the kit's identity tables through ImportUsers, in the source's (creation) order, which
// the rename rule follows. sessions are not carried (§4.3.6).
var (
	usersTable = table{
		name: "users",
		cols: []column{{"id", "text"}, {"username", "text"}, {"role", "text"}, {"password_hash", "text"},
			{"disabled", "integer"}, {"created_at", "integer"}, {"updated_at", "integer"}},
		key: []string{"id"},
	}
	identitiesTable = table{
		name: "identities",
		cols: []column{{"user_id", "text"}, {"issuer", "text"}, {"subject", "text"}, {"created_at", "integer"}},
		key:  []string{"user_id"},
	}
)

// queuedFields are what every queued or sending message keeps (spec §8.2 :750), compared by id.
const queuedFields = `id, subject, body_text, body_html, reply_to, sms_body, body_bytes, attempts, expires_at,
	next_attempt_at, locked_until`

// New returns the importer serve and migrate --import run. Imported identities are held to the API's OIDC_ISSUER
// (OQ-20), which serve reads from the same environment.
func New() importer.Source { return source{issuer: os.Getenv("OIDC_ISSUER")} }

type source struct{ issuer string }

var _ importer.UserSource = source{}

// Identify accepts a source whose schema_version holds one row, the integer 2.
func (source) Identify(ctx context.Context, src *sql.DB) (importer.SourceID, error) {
	unknown := &importer.Refusal{Code: importer.CodeSourceUnknown}
	var rows int
	var version any
	if err := src.QueryRowContext(ctx, `SELECT count(*), max(version) FROM schema_version`).Scan(&rows, &version); err != nil {
		return importer.SourceID{}, unknown
	}
	if v, ok := version.(int64); !ok || rows != 1 || v != schemaVersion {
		return importer.SourceID{}, unknown
	}
	return importer.SourceID{Kind: "schema_version", Value: strconv.Itoa(schemaVersion)}, nil
}

// PreFlight returns the source rows the import would not carry, by table and row id: a column of another storage
// class than its schema declares, or a value the service would refuse; and identities whose user is missing.
func (s source) PreFlight(ctx context.Context, src *sql.DB) ([]importer.Problem, error) {
	var problems []importer.Problem
	for _, t := range slices.Concat(carried, []table{usersTable, identitiesTable}) {
		err := each(ctx, src, t, func(v []any) error {
			problems = append(problems, t.problems(v)...)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	_, orphans, err := readUsers(ctx, src)
	return append(problems, orphans...), err
}

// problems are one row's problems: "type" alone when a column's storage class is wrong, else its rules' codes.
func (t table) problems(v []any) []importer.Problem {
	id := t.rowID(v)
	for i, c := range t.cols {
		if !strings.Contains(" "+c.types+" ", " "+storageClass(v[i])+" ") {
			return []importer.Problem{{Code: "type", ID: id}}
		}
	}
	if t.rules == nil {
		return nil
	}
	var out []importer.Problem
	for _, code := range t.rules(v) {
		out = append(out, importer.Problem{Code: code, ID: id})
	}
	return out
}

// rowID is <table>/<key values>: ids, numbers and enumerated names only, never content.
func (t table) rowID(v []any) string {
	parts := []string{t.name}
	for _, k := range t.key {
		for i, c := range t.cols {
			if c.name == k {
				parts = append(parts, keyString(v[i]))
			}
		}
	}
	return strings.Join(parts, "/")
}

func keyString(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case []byte:
		return hex.EncodeToString(v)
	}
	return fmt.Sprint(v)
}

// storageClass is SQLite's typeof for a scanned value.
func storageClass(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case int64:
		return "integer"
	case float64:
		return "real"
	case string:
		return "text"
	case []byte:
		return "blob"
	}
	return "unknown"
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// each calls fn on t's rows in key order, one row in memory at a time; v is reused between rows.
func each(ctx context.Context, db querier, t table, fn func(v []any) error) error {
	return eachRow(ctx, db, fmt.Sprintf(`SELECT %s FROM %s ORDER BY %s`, t.list(), t.name, strings.Join(t.key, ", ")), len(t.cols), fn)
}

func eachRow(ctx context.Context, db querier, query string, n int, fn func(v []any) error) error {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("legacy: %w", err)
	}
	defer rows.Close()
	v := make([]any, n)
	dest := make([]any, n)
	for i := range v {
		dest[i] = &v[i]
	}
	for rows.Next() {
		if err := rows.Scan(dest...); err != nil {
			return fmt.Errorf("legacy: %w", err)
		}
		if err := fn(v); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("legacy: %w", err)
	}
	return nil
}

// Import copies the carried tables verbatim, a row with a problem too, for Check to name by id (so foreign keys wait
// for commit), then the users through the kit's ImportUsers.
func (s source) Import(ctx context.Context, tx *sql.Tx, src *sql.DB) error {
	if _, err := tx.ExecContext(ctx, `PRAGMA defer_foreign_keys = ON`); err != nil {
		return fmt.Errorf("legacy: %w", err)
	}
	for _, t := range carried {
		if err := copyTable(ctx, tx, src, t); err != nil {
			return err
		}
	}
	users, _, err := readUsers(ctx, src)
	if err != nil {
		return err
	}
	// Renames are the host terminal's, which Import has no way to; Check re-derives each one.
	_, err = importer.ImportUsers(ctx, tx, users, importer.UserOptions{OIDCIssuer: s.issuer})
	return err
}

func copyTable(ctx context.Context, tx *sql.Tx, src *sql.DB, t table) error {
	marks := make([]string, len(t.cols))
	for i := range marks {
		marks[i] = "$" + strconv.Itoa(i+1)
	}
	ins, err := tx.PrepareContext(ctx, fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`, t.name, t.list(), strings.Join(marks, ", ")))
	if err != nil {
		return fmt.Errorf("legacy: import %s: %w", t.name, err)
	}
	defer ins.Close()
	return each(ctx, src, t, func(v []any) error {
		if _, err := ins.ExecContext(ctx, v...); err != nil {
			return fmt.Errorf("legacy: import %s: %w", t.name, err)
		}
		return nil
	})
}

// Users are the source's users as the kit imports them: Unix seconds (⌊ms ÷ 1000⌋), the legacy hash as the local
// identity's, and each legacy identity as an external one. The directory pre-flight resolves them.
func (source) Users(ctx context.Context, src *sql.DB) ([]importer.ImportedUser, error) {
	users, _, err := readUsers(ctx, src)
	return users, err
}

// readUsers returns the users without a problem, in the source's order, with their identities, and an identity whose
// user is missing as a foreign_key problem. A user's problem refuses in Check; its identities are left with it.
func readUsers(ctx context.Context, src *sql.DB) ([]importer.ImportedUser, []importer.Problem, error) {
	var users []importer.ImportedUser
	index := map[string]int{}
	err := eachRow(ctx, src, `SELECT `+usersTable.list()+` FROM users ORDER BY rowid`, len(usersTable.cols), func(v []any) error {
		if len(usersTable.problems(v)) > 0 {
			index[keyString(v[0])] = -1
			return nil
		}
		index[v[0].(string)] = len(users)
		users = append(users, importer.ImportedUser{
			ID: v[0].(string), Username: v[1].(string), Role: v[2].(string), PasswordHash: v[3].(string),
			Disabled: v[4].(int64) != 0, CreatedAt: seconds(v[5].(int64)), UpdatedAt: seconds(v[6].(int64)),
		})
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	var orphans []importer.Problem
	err = eachRow(ctx, src, `SELECT `+identitiesTable.list()+` FROM identities ORDER BY rowid`, len(identitiesTable.cols), func(v []any) error {
		if len(identitiesTable.problems(v)) > 0 {
			return nil
		}
		i, ok := index[v[0].(string)]
		if !ok {
			orphans = append(orphans, importer.Problem{Code: "foreign_key", ID: identitiesTable.rowID(v)})
		}
		if i < 0 || !ok {
			return nil
		}
		users[i].External = append(users[i].External, importer.ExternalIdentity{Issuer: v[1].(string), Subject: v[2].(string)})
		return nil
	})
	return users, orphans, err
}

// seconds is ⌊ms ÷ 1000⌋.
func seconds(ms int64) int64 {
	s := ms / 1000
	if ms%1000 < 0 {
		s--
	}
	return s
}

// Check holds what Import wrote to the source: counts, SHA-256 over every column in key order, PreFlight's rules on
// both sides (Run never calls PreFlight), the queued fields, foreign and unique keys, then CheckUsers.
func (s source) Check(ctx context.Context, tx *sql.Tx, src *sql.DB) (importer.Counts, []importer.Problem, error) {
	counts := importer.Counts{}
	var problems []importer.Problem
	seen := map[importer.Problem]bool{}
	add := func(ps ...importer.Problem) {
		for _, p := range ps {
			if !seen[p] {
				seen[p] = true
				problems = append(problems, p)
			}
		}
	}
	for _, t := range carried {
		count := `SELECT count(*) FROM ` + t.name
		var kitRows, srcRows int64
		if err := errors.Join(tx.QueryRowContext(ctx, count).Scan(&kitRows), src.QueryRowContext(ctx, count).Scan(&srcRows)); err != nil {
			return nil, nil, fmt.Errorf("legacy: check %s: %w", t.name, err)
		}
		counts[t.name] = kitRows
		if kitRows != srcRows {
			add(importer.Problem{Code: "count", ID: t.name})
		}
		var sums [2][]byte
		for i, db := range []querier{src, tx} {
			h := sha256.New()
			err := each(ctx, db, t, func(v []any) error {
				writeRow(h, v)
				add(t.problems(v)...)
				return nil
			})
			if err != nil {
				return nil, nil, err
			}
			sums[i] = h.Sum(nil)
		}
		if !bytes.Equal(sums[0], sums[1]) {
			add(importer.Problem{Code: "checksum", ID: t.name})
		}
	}
	queued, err := checkQueued(ctx, tx, src)
	if err != nil {
		return nil, nil, err
	}
	add(queued...)
	for _, k := range keyChecks {
		err := eachRow(ctx, tx, k.query, len(k.table.key), func(v []any) error {
			id := strings.Join(append([]string{k.table.name}, keyStrings(v)...), "/")
			add(importer.Problem{Code: k.code, ID: id})
			return nil
		})
		if err != nil {
			return nil, nil, err
		}
	}

	if err := each(ctx, src, usersTable, func(v []any) error { add(usersTable.problems(v)...); return nil }); err != nil {
		return nil, nil, err
	}
	if err := each(ctx, src, identitiesTable, func(v []any) error { add(identitiesTable.problems(v)...); return nil }); err != nil {
		return nil, nil, err
	}
	users, orphans, err := readUsers(ctx, src)
	if err != nil {
		return nil, nil, err
	}
	add(orphans...)
	userCounts, userProblems, err := importer.CheckUsers(ctx, tx, users, importer.UserOptions{OIDCIssuer: s.issuer})
	if err != nil {
		return nil, nil, err
	}
	for k, v := range userCounts {
		counts[k] = v
	}
	add(userProblems...)
	return counts, problems, nil
}

func keyStrings(v []any) []string {
	out := make([]string, len(v))
	for i, x := range v {
		out[i] = keyString(x)
	}
	return out
}

// keyChecks are the kit's rows a foreign key or unique key would refuse, by row id.
var keyChecks = []struct {
	code  string
	table table
	query string
}{
	{"foreign_key", carried[1], `SELECT m.id FROM messages m WHERE NOT EXISTS (SELECT 1 FROM requests r WHERE r.id = m.request_id) ORDER BY m.id`},
	{"foreign_key", carried[2], `SELECT a.message_id, a.n FROM attempts a WHERE NOT EXISTS (SELECT 1 FROM messages m WHERE m.id = a.message_id)
		ORDER BY a.message_id, a.n`},
	{"unique", carried[0], `SELECT r.id FROM requests r JOIN (SELECT app, idempotency_key FROM requests GROUP BY app, idempotency_key
		HAVING count(*) > 1) d ON d.app = r.app AND d.idempotency_key = r.idempotency_key ORDER BY r.id`},
	{"unique", carried[2], `SELECT message_id, n FROM attempts GROUP BY message_id, n HAVING count(*) > 1 ORDER BY message_id, n`},
}

// checkQueued compares the queued and sending messages of both sides by id, walking the two in id order; a message
// on one side only, or with a field that differs, is a queued problem.
func checkQueued(ctx context.Context, tx *sql.Tx, src *sql.DB) ([]importer.Problem, error) {
	// +state keeps the state index out, so the rows come in id order from the primary key rather than a sort, which
	// would hold every queued body in memory (temp_store is MEMORY).
	query := `SELECT ` + queuedFields + ` FROM messages WHERE +state IN ('queued', 'sending') ORDER BY id`
	srcRows, err := src.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("legacy: check queued: %w", err)
	}
	defer srcRows.Close()
	kitRows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("legacy: check queued: %w", err)
	}
	defer kitRows.Close()
	n := strings.Count(queuedFields, ",") + 1
	next := func(rows *sql.Rows) (string, []byte, bool, error) {
		if !rows.Next() {
			return "", nil, false, rows.Err()
		}
		v := make([]any, n)
		dest := make([]any, n)
		for i := range v {
			dest[i] = &v[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return "", nil, false, err
		}
		var b bytes.Buffer
		writeRow(&b, v)
		return keyString(v[0]), b.Bytes(), true, nil
	}
	var problems []importer.Problem
	queuedProblem := func(id string) { problems = append(problems, importer.Problem{Code: "queued", ID: "messages/" + id}) }
	sID, sRow, sOK, sErr := next(srcRows)
	kID, kRow, kOK, kErr := next(kitRows)
	for sErr == nil && kErr == nil && (sOK || kOK) {
		switch {
		case sOK && (!kOK || sID < kID):
			queuedProblem(sID)
			sID, sRow, sOK, sErr = next(srcRows)
		case kOK && (!sOK || kID < sID):
			queuedProblem(kID)
			kID, kRow, kOK, kErr = next(kitRows)
		default:
			if !bytes.Equal(sRow, kRow) {
				queuedProblem(sID)
			}
			sID, sRow, sOK, sErr = next(srcRows)
			kID, kRow, kOK, kErr = next(kitRows)
		}
	}
	if err := errors.Join(sErr, kErr); err != nil {
		return nil, fmt.Errorf("legacy: check queued: %w", err)
	}
	return problems, nil
}

// writeRow writes each value with its storage class and length, so that no two different rows write the same bytes.
func writeRow(w io.Writer, v []any) {
	for _, x := range v {
		var b []byte
		switch x := x.(type) {
		case nil:
			_, _ = w.Write([]byte{'n'})
			continue
		case int64:
			_, _ = w.Write([]byte{'i'})
			b = strconv.AppendInt(nil, x, 10)
		case float64:
			_, _ = w.Write([]byte{'r'})
			b = binary.BigEndian.AppendUint64(nil, math.Float64bits(x))
		case string:
			_, _ = w.Write([]byte{'t'})
			b = []byte(x)
		case []byte:
			_, _ = w.Write([]byte{'b'})
			b = x
		default:
			_, _ = fmt.Fprintf(w, "?%T", x)
		}
		_, _ = w.Write(binary.BigEndian.AppendUint64(nil, uint64(len(b))))
		_, _ = w.Write(b)
	}
}
