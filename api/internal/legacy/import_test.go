package legacy_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/acl"
	"github.com/davcs86/homelab-tenant-kit/go/identity/ldap"
	"github.com/davcs86/homelab-tenant-kit/go/importer"
	"github.com/davcs86/homelab-tenant-kit/go/importer/importertest"
	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
	"github.com/davcs86/homelab-tenant-kit/go/store/sqlite"
	"github.com/davcs86/homelab-tenant-kit/go/useradmin"

	aclfiles "github.com/davcs86/commsgun/api/acl"
	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/legacy"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/service"
	"github.com/davcs86/commsgun/api/internal/service/servicetest"
	"github.com/davcs86/commsgun/api/internal/store/migrations"
)

// The fixtures are testdata/legacy (its README), written by commsgun's own store at schema version 2, synthetic only.
const (
	legacyDir = "../../../testdata/legacy"
	srcFile   = "commsgun.db"
	// fixtureIssuer is the users fixture's identities' issuer, as the API's OIDC_ISSUER must name it.
	fixtureIssuer = "https://auth.legacy.example"
)

var (
	emptyFixture    = filepath.Join(legacyDir, "commsgun-v2-empty.db")
	messagesFixture = filepath.Join(legacyDir, "commsgun-v2-messages.db")
	usersFixture    = filepath.Join(legacyDir, "commsgun-v2-users.db")
)

// The users fixture's ids (testdata/legacy/README.md).
const (
	adminID  = "f7623697-e0ba-42e7-a1be-f9a7739bf3b0"
	aliceID  = "57aea77a-d014-44d4-aa47-88924b536b5a"
	bobID    = "e9a0ac2e-5a53-430d-8ada-8f2e4f7a0b9a"
	daveID   = "373eb88b-362c-46cd-9c5b-aea7221c9523"
	alice2ID = "a05f92bd-a7c4-40d6-a681-db1087b67fa1"
	opsID    = "50f9576c-6dc6-4548-88ab-e69ec968a369"
	carolID  = "722baa55-fadf-4024-9f69-f1da62dd66cb"
)

// The messages fixture's ids: legacy-sending's message, legacy-queued-two's first, legacy-sent's message and its
// request, and legacy-failed-retries' message (8 attempts).
const (
	sendingID   = "b8629ab6-7488-421f-88bf-5b6f9029da39"
	queuedID    = "3d280b33-2552-4e35-9b32-513bbd4f2bd6"
	sentID      = "2df72853-1606-478b-bb50-9a76a570ebcc"
	sentReqID   = "fffaabbc-dc29-4f8a-af7a-da291c7bd736"
	retriesID   = "8bc90849-ec3a-4b9b-861a-6c4c2c369aa5"
	smsHeldID   = "0c7788d0-f69a-4b4c-80fa-8564f09a717b"
	failedReqID = "afdea8c7-9962-4cd2-8f86-7f69aa4926c3"
)

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

// TestMain gives the package the API's OIDC_ISSUER the users fixture was written under; a test that needs another sets
// its own.
func TestMain(m *testing.M) {
	if err := os.Setenv("OIDC_ISSUER", fixtureIssuer); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// legacyCopy copies a fixture into a fresh IMPORT_FROM directory and returns that directory.
func legacyCopy(t testing.TB, from string) string {
	t.Helper()
	dir := t.TempDir()
	b, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, srcFile), b, 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// tamper runs statements on the legacy copy in dir, as a legacy writer could have.
func tamper(t testing.TB, dir string, stmts ...string) {
	t.Helper()
	w, r, err := sqlite.Open(context.Background(), filepath.Join(dir, srcFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close(); _ = w.Close() }()
	for _, s := range stmts {
		if _, err := w.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
}

func roles(t testing.TB) acl.RoleSet {
	t.Helper()
	rs, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

// kitDB opens and migrates the kit's database in dir, as serve does before an import.
func kitDB(t testing.TB, dir string) *kitstore.DB {
	t.Helper()
	ctx := context.Background()
	db, err := kitstore.Open(ctx, kitstore.Config{Driver: "sqlite", DataDir: dir, Name: "commsgun", SecureDelete: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migrations.Run(ctx, db, roles(t)); err != nil {
		t.Fatal(err)
	}
	return db
}

// runImportIn is serve's import into dataDir: the kit's Run on the migrated kit database, src the tenant's importer.
func runImportIn(t testing.TB, dataDir string, src importer.Source, from string, dir importer.Directory) (*kitstore.DB, importer.Outcome, error) {
	t.Helper()
	db := kitDB(t, dataDir)
	s := importer.Settings{DataDir: dataDir, From: from, File: srcFile, Directory: dir}
	out, err := importer.Run(context.Background(), db, s, src, discard)
	return db, out, err
}

func runImport(t testing.TB, src importer.Source, from string) (*kitstore.DB, importer.Outcome, error) {
	t.Helper()
	return runImportIn(t, t.TempDir(), src, from, nil)
}

// checkOnly is migrate --import-check.
func checkOnly(t testing.TB, from string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := importer.CheckOnly(context.Background(), importer.Settings{DataDir: t.TempDir(), From: from, File: srcFile}, legacy.New(), &out)
	return out.String(), err
}

func refusalCode(err error) string {
	if r := (*importer.Refusal)(nil); errors.As(err, &r) {
		return r.Code
	}
	return fmt.Sprintf("not a refusal: %v", err)
}

func scalar[T any](t testing.TB, db *sql.DB, query string, args ...any) T {
	t.Helper()
	var v T
	if err := db.QueryRow(query, args...).Scan(&v); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return v
}

// carried are the tables Import copies, each with its key in the order Check reads it.
var carried = []struct{ name, order string }{
	{"requests", "id"},
	{"messages", "id"},
	{"attempts", "message_id, n"},
	{"rate_counters", "scope, window_kind, window_start"},
	{"provider_pauses", "provider"},
}

// kitTables are the kit's tables an import writes besides the carried ones.
var kitTables = []string{"users", "identities", "directory_roles", "assignments", "sessions"}

// assertNothingWritten checks a refused import: no marker, and no row in a table Import writes.
func assertNothingWritten(t testing.TB, db *kitstore.DB) {
	t.Helper()
	r := db.Reader()
	if n := scalar[int](t, r, `SELECT count(*) FROM sqlite_schema WHERE name = 'tenantkit_import'`); n != 0 {
		t.Error("the marker table exists")
	}
	for _, c := range carried {
		if n := scalar[int](t, r, `SELECT count(*) FROM `+c.name); n != 0 {
			t.Errorf("%s holds %d rows, want 0", c.name, n)
		}
	}
	for _, table := range kitTables {
		if n := scalar[int](t, r, `SELECT count(*) FROM `+table); n != 0 {
			t.Errorf("%s holds %d rows, want 0", table, n)
		}
	}
}

// columns lists table's columns in schema order.
func columns(t testing.TB, db *sql.DB, table string) []string {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM pragma_table_info($1) ORDER BY cid`, table)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// quoted returns every row of query as SQL literals, which carry each value's type as well as its bytes.
func quoted(t testing.TB, db *sql.DB, query string, args ...any) [][]string {
	t.Helper()
	rows, err := db.Query(query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	var out [][]string
	for rows.Next() {
		row := make([]string, len(cols))
		ptrs := make([]any, len(cols))
		for i := range row {
			ptrs[i] = &row[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// quotedTable is every column of every row of table, quoted, in key order.
func quotedTable(t testing.TB, db *sql.DB, table, order string) [][]string {
	t.Helper()
	cols := columns(t, db, table)
	exprs := make([]string, len(cols))
	for i, c := range cols {
		exprs[i] = "quote(" + c + ")"
	}
	return quoted(t, db, fmt.Sprintf(`SELECT %s FROM %s ORDER BY %s`, strings.Join(exprs, ", "), table, order))
}

func openSource(t testing.TB, dir string) *sql.DB {
	t.Helper()
	w, r, err := sqlite.Open(context.Background(), filepath.Join(dir, srcFile))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close(); _ = w.Close() })
	return r
}

func TestSchemaVersion2Identified(t *testing.T) {
	for _, f := range []string{emptyFixture, messagesFixture, usersFixture} {
		t.Run(filepath.Base(f), func(t *testing.T) {
			from := legacyCopy(t, f)
			out, err := checkOnly(t, from)
			if err != nil || !strings.HasPrefix(out, "source schema_version 2\n") {
				t.Fatalf("check: %v\n%s", err, out)
			}
			db, _, err := runImport(t, legacy.New(), from)
			if err != nil {
				t.Fatal(err)
			}
			var kind, value string
			if err := db.Reader().QueryRow(`SELECT source_kind, source_value FROM tenantkit_import`).Scan(&kind, &value); err != nil {
				t.Fatal(err)
			}
			if kind != "schema_version" || value != "2" {
				t.Errorf("marker %s %s, want schema_version 2", kind, value)
			}
		})
	}
}

func TestOtherSchemaRefused(t *testing.T) {
	cases := map[string]func(t *testing.T) string{
		"another service's database": func(t *testing.T) string {
			dir := t.TempDir()
			importertest.Legacy(t, filepath.Join(dir, srcFile), 3)
			return dir
		},
		"version 1": func(t *testing.T) string {
			dir := legacyCopy(t, messagesFixture)
			tamper(t, dir, `UPDATE schema_version SET version = 1`)
			return dir
		},
		"version 3": func(t *testing.T) string {
			dir := legacyCopy(t, messagesFixture)
			tamper(t, dir, `UPDATE schema_version SET version = 3`)
			return dir
		},
		"version 2 as bytes": func(t *testing.T) string {
			dir := legacyCopy(t, messagesFixture)
			tamper(t, dir, `UPDATE schema_version SET version = CAST('2' AS BLOB)`)
			return dir
		},
		"no schema_version": func(t *testing.T) string {
			dir := legacyCopy(t, messagesFixture)
			tamper(t, dir, `DROP TABLE schema_version`)
			return dir
		},
		"empty schema_version": func(t *testing.T) string {
			dir := legacyCopy(t, messagesFixture)
			tamper(t, dir, `DELETE FROM schema_version`)
			return dir
		},
		"two versions": func(t *testing.T) string {
			dir := legacyCopy(t, messagesFixture)
			tamper(t, dir, `INSERT INTO schema_version VALUES (2)`)
			return dir
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			from := build(t)
			if _, err := checkOnly(t, from); refusalCode(err) != importer.CodeSourceUnknown {
				t.Errorf("check: %v, want %s", err, importer.CodeSourceUnknown)
			}
			db, _, err := runImport(t, legacy.New(), from)
			if refusalCode(err) != importer.CodeSourceUnknown {
				t.Fatalf("import: %v, want %s", err, importer.CodeSourceUnknown)
			}
			assertNothingWritten(t, db)
		})
	}
}

// addedColumns are the columns later migrations gave the carried tables.
var addedColumns = map[string][]string{"messages": {"pinned_until"}, "attempts": {"provider"}}

func TestImportCarriesEveryColumn(t *testing.T) {
	from := legacyCopy(t, messagesFixture)
	db, out, err := runImport(t, legacy.New(), from)
	if err != nil {
		t.Fatal(err)
	}
	want := importer.Counts{"requests": 13, "messages": 14, "attempts": 15, "rate_counters": 30, "provider_pauses": 1,
		"users": 0, "identities": 0, "directory_roles": 0, "assignments": 0}
	if fmt.Sprint(out.Counts) != fmt.Sprint(want) || len(out.Problems) != 0 {
		t.Fatalf("outcome %v %v, want %v and no problem", out.Counts, out.Problems, want)
	}
	src := openSource(t, from)
	// The kit's tables have the source's columns, in order, then addedColumns: messages has 28 (Phase 5b Disagreements 1).
	if n := len(columns(t, src, "messages")); n != 28 {
		t.Fatalf("messages has %d columns, want 28", n)
	}
	for _, c := range carried {
		added := addedColumns[c.name]
		if got, want := columns(t, db.Reader(), c.name), append(columns(t, src, c.name), added...); !slices.Equal(got, want) {
			t.Fatalf("%s: kit columns %v, source %v", c.name, got, want)
		}
		got, want := quotedTable(t, db.Reader(), c.name, c.order), quotedTable(t, src, c.name, c.order)
		for i, row := range got {
			carried := len(row) - len(added)
			if slices.ContainsFunc(row[carried:], func(v string) bool { return v != "NULL" }) {
				t.Errorf("%s: the import wrote %v", c.name, added)
			}
			got[i] = row[:carried]
		}
		if len(want) == 0 || !slices.EqualFunc(got, want, slices.Equal) {
			t.Errorf("%s: the kit's rows differ from the source's", c.name)
		}
	}
	// body_hash is carried as bytes: a BLOB of 32.
	if n := scalar[int](t, db.Reader(), `SELECT count(*) FROM requests WHERE typeof(body_hash) = 'blob' AND length(body_hash) = 32`); n != 13 {
		t.Errorf("%d body_hash BLOBs of 32 bytes, want 13", n)
	}

	// The users fixture: sessions are not carried (§4.3.6), and its users and identities are the kit's.
	from = legacyCopy(t, usersFixture)
	db, out, err = runImport(t, legacy.New(), from)
	if err != nil {
		t.Fatalf("users: %v %v", err, out.Problems)
	}
	want = importer.Counts{"requests": 0, "messages": 0, "attempts": 0, "rate_counters": 0, "provider_pauses": 0,
		"users": 7, "identities": 10, "directory_roles": 2, "assignments": 4}
	if fmt.Sprint(out.Counts) != fmt.Sprint(want) || len(out.Problems) != 0 {
		t.Fatalf("users outcome %v %v, want %v and no problem", out.Counts, out.Problems, want)
	}
	if n := scalar[int](t, db.Reader(), `SELECT count(*) FROM sessions`); n != 0 {
		t.Errorf("%d kit sessions, want none: legacy sessions are not carried", n)
	}
	src = openSource(t, from)
	// Each user's password hash is the local identity's, byte for byte; each legacy identity is the kit's verbatim.
	if got, want := quoted(t, db.Reader(), `SELECT quote(user_id), quote(secret_hash) FROM identities WHERE issuer = 'local' ORDER BY user_id`),
		quoted(t, src, `SELECT quote(id), quote(password_hash) FROM users ORDER BY id`); !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("local identities %v, want the legacy hashes %v", got, want)
	}
	if got, want := quoted(t, db.Reader(), `SELECT quote(user_id), quote(issuer), quote(subject), quote(secret_hash) FROM identities WHERE issuer <> 'local' ORDER BY user_id`),
		quoted(t, src, `SELECT quote(user_id), quote(issuer), quote(subject), 'NULL' FROM identities ORDER BY user_id`); !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("external identities %v, want %v", got, want)
	}
	if got, want := quoted(t, db.Reader(), `SELECT quote(id), quote(disabled) FROM users ORDER BY id`),
		quoted(t, src, `SELECT quote(id), quote(disabled) FROM users ORDER BY id`); !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("users %v, want %v", got, want)
	}
}

// tampering is the real importer with changes made inside the import's transaction, between Import and Check.
type tampering struct {
	importer.Source
	stmts []string
}

func (s tampering) Import(ctx context.Context, tx *sql.Tx, src *sql.DB) error {
	if err := s.Source.Import(ctx, tx, src); err != nil {
		return err
	}
	// Foreign keys are checked at commit, which a refused import never reaches: Check must find what they would.
	stmts := append([]string{`PRAGMA defer_foreign_keys = ON`}, s.stmts...)
	for _, stmt := range stmts {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("%s: %w", stmt, err)
		}
	}
	return nil
}

// columnChange changes one column of one row, keeping its type: text gains a character, an integer grows by one, a
// blob becomes another of its length.
func columnChange(table, where, col, typ string) string {
	set := map[string]string{
		"TEXT":    `COALESCE(%[1]s, '') || '~'`,
		"INTEGER": `COALESCE(%[1]s, 0) + 1`,
		"BLOB":    `zeroblob(length(%[1]s))`,
	}[typ]
	return fmt.Sprintf(`UPDATE %s SET %s = %s WHERE %s`, table, col, fmt.Sprintf(set, col), where)
}

// rebuild recreates table without its unique constraints, rows and all, so that a duplicate can be written.
func rebuild(table, cols string) []string {
	for _, added := range addedColumns[table] {
		cols += ", " + added + " TEXT"
	}
	return []string{
		fmt.Sprintf(`CREATE TABLE %[1]s_loose (%[2]s)`, table, cols),
		fmt.Sprintf(`INSERT INTO %[1]s_loose SELECT * FROM %[1]s`, table),
		fmt.Sprintf(`DROP TABLE %s`, table),
		fmt.Sprintf(`ALTER TABLE %[1]s_loose RENAME TO %[1]s`, table),
	}
}

type invariant struct {
	name    string
	fixture string
	// written changes what Import wrote; source changes the legacy file before the import.
	written, source []string
	code, id        string
}

// columnInvariants change each column of each carried table in the kit's copy; the table's checksum catches each.
func columnInvariants(t *testing.T) []invariant {
	where := map[string]string{
		"requests":        `id = '` + sentReqID + `'`,
		"messages":        `id = '` + sentID + `'`,
		"attempts":        `message_id = '` + retriesID + `' AND n = 8`,
		"rate_counters":   `rowid = (SELECT min(rowid) FROM rate_counters)`,
		"provider_pauses": `provider = 'provider:email:resend'`,
	}
	src := openSource(t, legacyCopy(t, messagesFixture))
	var out []invariant
	for _, c := range carried {
		rows, err := src.Query(`SELECT name, type FROM pragma_table_info($1) ORDER BY cid`, c.name)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var col, typ string
			if err := rows.Scan(&col, &typ); err != nil {
				t.Fatal(err)
			}
			out = append(out, invariant{name: c.name + "." + col, fixture: messagesFixture,
				written: []string{columnChange(c.name, where[c.name], col, typ)}, code: "checksum", id: c.name})
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// queuedFields are §8.2's field set that every queued or sending message keeps.
var queuedFields = []struct{ col, typ string }{
	{"id", "TEXT"}, {"subject", "TEXT"}, {"body_text", "TEXT"}, {"body_html", "TEXT"}, {"reply_to", "TEXT"},
	{"sms_body", "TEXT"}, {"body_bytes", "INTEGER"}, {"attempts", "INTEGER"}, {"expires_at", "INTEGER"},
	{"next_attempt_at", "INTEGER"}, {"locked_until", "INTEGER"},
}

func TestCheckFailsOnEachInvariant(t *testing.T) {
	cases := columnInvariants(t)
	for _, f := range queuedFields {
		cases = append(cases, invariant{name: "queued " + f.col, fixture: messagesFixture,
			written: []string{columnChange("messages", `id = '`+sendingID+`'`, f.col, f.typ)}, code: "queued", id: "messages/" + sendingID})
	}
	requestsLoose := `id TEXT PRIMARY KEY, app TEXT NOT NULL, idempotency_key TEXT NOT NULL, body_hash BLOB NOT NULL,
		created_at INTEGER NOT NULL`
	attemptsLoose := `message_id TEXT NOT NULL REFERENCES messages(id), n INTEGER NOT NULL, started_at INTEGER NOT NULL,
		duration_ms INTEGER NOT NULL, outcome TEXT NOT NULL, error_type TEXT, provider_status INTEGER, provider_error TEXT,
		message TEXT NOT NULL DEFAULT ''`
	cases = append(cases,
		invariant{name: "queued set gains a message", fixture: messagesFixture,
			written: []string{`UPDATE messages SET state = 'queued' WHERE id = '` + sentID + `'`}, code: "queued", id: "messages/" + sentID},
		invariant{name: "queued set loses a message", fixture: messagesFixture,
			written: []string{`UPDATE messages SET state = 'expired' WHERE id = '` + queuedID + `'`}, code: "queued", id: "messages/" + queuedID},
		invariant{name: "messages.request_id foreign key", fixture: messagesFixture,
			written: []string{`DELETE FROM requests WHERE id = '` + sentReqID + `'`}, code: "foreign_key", id: "messages/" + sentID},
		invariant{name: "attempts.message_id foreign key", fixture: messagesFixture,
			written: []string{`DELETE FROM messages WHERE id = '` + sentID + `'`}, code: "foreign_key", id: "attempts/" + sentID + "/1"},
		invariant{name: "UNIQUE (app, idempotency_key)", fixture: messagesFixture,
			written: append(rebuild("requests", requestsLoose),
				`UPDATE requests SET idempotency_key = 'legacy-delivered' WHERE id = '`+sentReqID+`'`),
			code: "unique", id: "requests/" + sentReqID},
		invariant{name: "UNIQUE (message_id, n)", fixture: messagesFixture,
			written: append(rebuild("attempts", attemptsLoose),
				`UPDATE attempts SET n = 1 WHERE message_id = '`+retriesID+`' AND n = 2`),
			code: "unique", id: "attempts/" + retriesID + "/1"},
		invariant{name: "state domain", fixture: messagesFixture,
			written: []string{`UPDATE messages SET state = 'pending' WHERE id = '` + sentID + `'`}, code: "state", id: "messages/" + sentID},
		invariant{name: "channel domain", fixture: messagesFixture,
			written: []string{`UPDATE messages SET channel = 'push' WHERE id = '` + sentID + `'`}, code: "channel", id: "messages/" + sentID},
		invariant{name: "body_hash 32 bytes", fixture: messagesFixture,
			written: []string{`UPDATE requests SET body_hash = zeroblob(31) WHERE id = '` + sentReqID + `'`}, code: "body_hash", id: "requests/" + sentReqID},
		invariant{name: "body_hash as bytes", fixture: messagesFixture,
			written: []string{`UPDATE requests SET body_hash = hex(body_hash) WHERE id = '` + sentReqID + `'`}, code: "type", id: "requests/" + sentReqID},
		invariant{name: "column type", fixture: messagesFixture,
			written: []string{`UPDATE messages SET attempts = '1 attempt' WHERE id = '` + sentID + `'`}, code: "type", id: "messages/" + sentID},
		invariant{name: "messages row", fixture: messagesFixture,
			written: []string{`DELETE FROM attempts WHERE message_id = '` + sentID + `'`, `DELETE FROM messages WHERE id = '` + sentID + `'`},
			code:    "count", id: "messages"},
		invariant{name: "requests row", fixture: messagesFixture,
			written: []string{`INSERT INTO requests VALUES ('extra', 'ops', 'extra', zeroblob(32), 1)`}, code: "count", id: "requests"},
		invariant{name: "attempts row", fixture: messagesFixture,
			written: []string{`DELETE FROM attempts WHERE message_id = '` + sentID + `'`}, code: "count", id: "attempts"},
		invariant{name: "rate_counters row", fixture: messagesFixture,
			written: []string{`DELETE FROM rate_counters WHERE rowid = (SELECT min(rowid) FROM rate_counters)`}, code: "count", id: "rate_counters"},
		invariant{name: "provider_pauses row", fixture: messagesFixture,
			written: []string{`DELETE FROM provider_pauses`}, code: "count", id: "provider_pauses"},
		// The source's own rows: Import leaves out what it could not carry; Check names it by id.
		invariant{name: "source column type", fixture: messagesFixture,
			source: []string{`UPDATE messages SET created_at = 'yesterday' WHERE id = '` + sentID + `'`}, code: "type", id: "messages/" + sentID},
		invariant{name: "source state", fixture: messagesFixture,
			source: []string{`UPDATE messages SET state = 'pending' WHERE id = '` + sentID + `'`}, code: "state", id: "messages/" + sentID},
		invariant{name: "source users type", fixture: usersFixture,
			source: []string{`UPDATE users SET created_at = 'yesterday' WHERE id = '` + bobID + `'`}, code: "type", id: "users/" + bobID},
		invariant{name: "source identity without a user", fixture: usersFixture,
			source: []string{`PRAGMA foreign_keys = OFF`, `INSERT INTO identities VALUES ('gone', 'https://auth.legacy.example', 'sub-gone', 1)`},
			code:   "foreign_key", id: "identities/gone"},
		// CheckUsers, given what the source implies.
		invariant{name: "users.updated_at", fixture: usersFixture,
			written: []string{`UPDATE users SET updated_at = created_at WHERE id = '` + bobID + `'`}, code: "user", id: bobID},
		invariant{name: "users.created_at", fixture: usersFixture,
			written: []string{`UPDATE users SET created_at = created_at + 1 WHERE id = '` + bobID + `'`}, code: "user", id: bobID},
		invariant{name: "users.disabled", fixture: usersFixture,
			written: []string{`UPDATE users SET disabled = 0 WHERE id = '` + bobID + `'`}, code: "user", id: bobID},
		invariant{name: "users rename", fixture: usersFixture,
			written: []string{`UPDATE users SET username = 'alice2' WHERE id = '` + alice2ID + `'`}, code: "rename", id: alice2ID},
		invariant{name: "local hash", fixture: usersFixture,
			written: []string{`UPDATE identities SET secret_hash = secret_hash || 'x' WHERE user_id = '` + adminID + `' AND issuer = 'local'`},
			code:    "identity", id: adminID},
		invariant{name: "external identity", fixture: usersFixture,
			written: []string{`UPDATE identities SET subject = 'sub-other' WHERE user_id = '` + aliceID + `' AND issuer <> 'local'`},
			code:    "identity", id: aliceID},
		invariant{name: "directory role", fixture: usersFixture,
			written: []string{`DELETE FROM directory_roles WHERE user_id = '` + carolID + `'`}, code: "roles", id: carolID},
		invariant{name: "disabled directory user's role", fixture: usersFixture,
			written: []string{`INSERT INTO directory_roles (user_id, role) VALUES ('` + daveID + `', 'admin')`}, code: "roles", id: daveID},
		invariant{name: "assignment", fixture: usersFixture,
			written: []string{`DELETE FROM assignments WHERE user_id = '` + bobID + `'`}, code: "roles", id: bobID},
		invariant{name: "hash parameters", fixture: usersFixture,
			source: []string{`UPDATE users SET password_hash = replace(password_hash, 'm=19456', 'm=65536') WHERE id = '` + opsID + `'`},
			code:   "hash", id: opsID},
	)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			from := legacyCopy(t, c.fixture)
			src := legacy.New()
			if c.source != nil {
				tamper(t, from, c.source...)
			}
			if c.written != nil {
				src = tampering{Source: src, stmts: c.written}
			}
			db, out, err := runImport(t, src, from)
			if refusalCode(err) != importer.CodeCheckFailed {
				t.Fatalf("import: %v, want %s", err, importer.CodeCheckFailed)
			}
			if !slices.Contains(out.Problems, importer.Problem{Code: c.code, ID: c.id}) {
				t.Errorf("problems %v, want %s %s", out.Problems, c.code, c.id)
			}
			assertNothingWritten(t, db)
		})
	}
}

func TestPreFlightReportsByID(t *testing.T) {
	from := legacyCopy(t, messagesFixture)
	tamper(t, from,
		`UPDATE requests SET body_hash = zeroblob(16) WHERE id = '`+sentReqID+`'`,
		`UPDATE requests SET created_at = 1.5 WHERE id = '`+failedReqID+`'`,
		`UPDATE messages SET state = 'pending', channel = 'push' WHERE id = '`+sentID+`'`,
		`UPDATE messages SET sms_body = x'00' WHERE id = '`+smsHeldID+`'`,
		`UPDATE attempts SET duration_ms = 'slow' WHERE message_id = '`+retriesID+`' AND n = 3`,
		`UPDATE rate_counters SET count = 'many' WHERE scope = 'provider:email:resend' AND window_kind = 'day'`,
		`UPDATE provider_pauses SET until = 'later'`,
	)
	out, err := checkOnly(t, from)
	if refusalCode(err) != importer.CodeCheckFailed {
		t.Errorf("check: %v, want %s", err, importer.CodeCheckFailed)
	}
	want := "source schema_version 2\n" +
		"problems: 8\n" +
		"type requests/" + failedReqID + "\n" +
		"body_hash requests/" + sentReqID + "\n" +
		"type messages/" + smsHeldID + "\n" +
		"state messages/" + sentID + "\n" +
		"channel messages/" + sentID + "\n" +
		"type attempts/" + retriesID + "/3\n" +
		"type rate_counters/provider:email:resend/day/1796083200000\n" +
		"type provider_pauses/provider:email:resend\n"
	if out != want {
		t.Errorf("printed:\n%s\nwant:\n%s", out, want)
	}

	users := legacyCopy(t, usersFixture)
	tamper(t, users,
		`UPDATE users SET disabled = 'no' WHERE id = '`+carolID+`'`,
		`PRAGMA foreign_keys = OFF`,
		`INSERT INTO identities VALUES ('gone', 'https://auth.legacy.example', 'sub-gone', 1)`,
	)
	out, err = checkOnly(t, users)
	if refusalCode(err) != importer.CodeCheckFailed {
		t.Errorf("users check: %v, want %s", err, importer.CodeCheckFailed)
	}
	// Kit v1.3.4 prints decision 21's renames between the version and the problems, in import order.
	want = "source schema_version 2\nrenamed: _alice -> alice-a05f92\nrenamed: .ops -> ops\nproblems: 2\ntype users/" + carolID +
		"\nforeign_key identities/gone\n"
	if out != want {
		t.Errorf("printed:\n%s\nwant:\n%s", out, want)
	}
	for _, f := range []string{emptyFixture, messagesFixture, usersFixture} {
		clean, err := checkOnly(t, legacyCopy(t, f))
		if err != nil || !strings.HasSuffix(clean, "problems: 0\n") {
			t.Errorf("%s untouched: %v\n%s", filepath.Base(f), err, clean)
		}
	}
}

// resendStandIn answers Resend's send API, counting each Idempotency-Key it is sent.
type resendStandIn struct {
	mu   sync.Mutex
	keys map[string]int
}

func (s *resendStandIn) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	key := r.Header.Get("Idempotency-Key")
	s.keys[key]++
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"id":"re_%s"}`, key)
}

func (s *resendStandIn) sent() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]int{}
	for k, v := range s.keys {
		out[k] = v
	}
	return out
}

const resendKey = "re_test_import_not_a_real_key_000000000"

// serviceEnv is COMMSGUN_CONFIG for the messages fixture's apps, with Resend as email's provider and no SMS provider.
func serviceEnv(k string) string {
	var apps []map[string]any
	keys := map[string]map[string]string{}
	for _, id := range []string{"xstockstrat", "xstockstrat-staging", "ops", "authelia"} {
		app := map[string]any{"id": id, "channels": map[string]any{"email": map[string]any{
			"per_minute": 100, "per_day": 1000, "senders": []string{"ops@legacy.example"}}}}
		class := "app"
		if id == "authelia" {
			app["smtp_submission"], class = true, "smtp"
		}
		apps = append(apps, app)
		keys[id] = map[string]string{"key": "import-test-key-" + id + "-0123456789abcdef0123456789", "class": class}
	}
	cfg, err := json.Marshal(map[string]any{"apps": apps,
		"providers": map[string]any{"email": map[string]any{"name": "resend", "per_minute": 100, "per_day": 1000}, "sms": nil}})
	if err != nil {
		panic(err)
	}
	keysJSON, err := json.Marshal(keys)
	if err != nil {
		panic(err)
	}
	return map[string]string{"COMMSGUN_CONFIG": string(cfg), "SERVICE_KEYS": string(keysJSON), "RESEND_API_KEY": resendKey,
		"CREDENTIALS_KEY": strings.Repeat("k", 32)}[k]
}

func TestQueuedMessageSentOnceAfterImport(t *testing.T) {
	ctx := context.Background()
	from := legacyCopy(t, messagesFixture)
	dataDir := t.TempDir()
	db, _, err := runImportIn(t, dataDir, legacy.New(), from, nil)
	if err != nil {
		t.Fatal(err)
	}
	src := openSource(t, from)
	due := quoted(t, src, `SELECT id FROM messages WHERE channel = 'email' AND state IN ('queued', 'sending') ORDER BY id`)
	if !slices.ContainsFunc(due, func(r []string) bool { return r[0] == queuedID }) || len(due) != 5 {
		t.Fatalf("the fixture's due email messages %v", due)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	standIn := &resendStandIn{keys: map[string]int{}}
	srv := httptest.NewServer(standIn)
	t.Cleanup(srv.Close)
	// After the fixture's pause and legacy-sending's lease, before any queued message expires.
	clk := clock.NewFake(time.UnixMilli(1796123600000).UTC())
	o, err := servicetest.Open(dataDir, serviceEnv, discard, service.Options{Clock: clk, Rand: func() float64 { return 0.5 },
		Build: func(_ model.Channel, _ string, s provider.Spec) provider.Provider {
			return provider.NewResend(s.Credential, srv.Client(), srv.URL)
		}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = o.Close() })
	rt := o.Service.Runtime()
	for range 3 {
		if err := rt.Worker.Tick(ctx); err != nil {
			t.Fatal(err)
		}
		clk.Advance(time.Minute)
	}
	sent := standIn.sent()
	for _, r := range due {
		id := r[0]
		if sent[id] != 1 {
			t.Errorf("message %s sent %d times with its id as the Idempotency-Key, want once", id, sent[id])
		}
		var state, providerID string
		if err := o.DB.Reader().QueryRow(`SELECT state, provider_message_id FROM messages WHERE id = $1`, id).Scan(&state, &providerID); err != nil {
			t.Fatal(err)
		}
		if state != string(model.StateSent) || providerID != "re_"+id {
			t.Errorf("message %s is %s with provider id %s, want sent with re_%s", id, state, providerID, id)
		}
	}
	if len(sent) != len(due) {
		t.Errorf("the provider was sent %v, want exactly the due messages %v", sent, due)
	}
}

func TestRenamesFollowDecision21(t *testing.T) {
	db, _, err := runImport(t, legacy.New(), legacyCopy(t, usersFixture))
	if err != nil {
		t.Fatal(err)
	}
	got := quoted(t, db.Reader(), `SELECT id, username FROM users ORDER BY id`)
	// testdata/legacy/README.md's "Kit name": names the kit accepts are kept, then the rest renamed in the source's
	// order; '_alice' strips to alice, which is held, so it takes the first 6 of its id's [a-z0-9].
	want := map[string]string{adminID: "admin", aliceID: "alice", bobID: "bob", daveID: "dave", alice2ID: "alice-a05f92",
		opsID: "ops", carolID: "carol.sso"}
	if len(got) != len(want) {
		t.Fatalf("users %v, want %v", got, want)
	}
	for _, r := range got {
		if want[r[0]] != r[1] {
			t.Errorf("user %s is %q, want %q", r[0], r[1], want[r[0]])
		}
	}

	t.Run("a collision on the 6-character suffix takes 8", func(t *testing.T) {
		from := legacyCopy(t, usersFixture)
		tamper(t, from, `UPDATE users SET username = 'alice-a05f92' WHERE id = '`+bobID+`'`)
		db, _, err := runImport(t, legacy.New(), from)
		if err != nil {
			t.Fatal(err)
		}
		if name := scalar[string](t, db.Reader(), `SELECT username FROM users WHERE id = $1`, alice2ID); name != "alice-a05f92bd" {
			t.Errorf("_alice became %q, want alice-a05f92bd", name)
		}
	})
	t.Run("renamed users collide in the source's creation order", func(t *testing.T) {
		from := legacyCopy(t, usersFixture)
		// _alice was created before -carol.sso, though her id sorts after carol's: she keeps carol.sso.
		tamper(t, from, `UPDATE users SET username = '.carol.sso' WHERE id = '`+alice2ID+`'`)
		db, _, err := runImport(t, legacy.New(), from)
		if err != nil {
			t.Fatal(err)
		}
		got := quoted(t, db.Reader(), `SELECT id, username FROM users WHERE id IN ($1, $2) ORDER BY id`, carolID, alice2ID)
		if fmt.Sprint(got) != fmt.Sprint([][]string{{carolID, "carol.sso-722baa"}, {alice2ID, "carol.sso"}}) {
			t.Errorf("users %v, want _alice as carol.sso and carol as carol.sso-722baa", got)
		}
	})
	t.Run("a name the rule cannot resolve refuses the import", func(t *testing.T) {
		from := legacyCopy(t, usersFixture)
		tamper(t, from, `UPDATE users SET username = '___' WHERE id = '`+opsID+`'`)
		db, _, err := runImport(t, legacy.New(), from)
		if refusalCode(err) != importer.CodeCheckFailed {
			t.Fatalf("import: %v, want %s", err, importer.CodeCheckFailed)
		}
		assertNothingWritten(t, db)
	})
}

func TestUpdatedAtCarried(t *testing.T) {
	from := legacyCopy(t, usersFixture)
	// Milliseconds that do not round to the second: the kit keeps ⌊ms ÷ 1000⌋.
	tamper(t, from, `UPDATE users SET created_at = 1796115605999, updated_at = 1796115606999 WHERE id = '`+bobID+`'`)
	db, _, err := runImport(t, legacy.New(), from)
	if err != nil {
		t.Fatal(err)
	}
	src := openSource(t, from)
	want := quoted(t, src, `SELECT id, created_at / 1000, updated_at / 1000 FROM users ORDER BY id`)
	got := quoted(t, db.Reader(), `SELECT id, created_at, updated_at FROM users ORDER BY id`)
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("kit users (id, created_at, updated_at) %v, want %v", got, want)
	}
	if n := scalar[int](t, db.Reader(), `SELECT count(*) FROM users WHERE created_at = updated_at`); n != 5 {
		t.Errorf("%d users whose updated_at equals created_at, want 5 (bob's and dave's differ)", n)
	}
	if at := scalar[int64](t, db.Reader(), `SELECT updated_at FROM users WHERE id = $1`, bobID); at != 1796115606 {
		t.Errorf("bob's updated_at %d, want 1796115606", at)
	}

	// Kept live (OQ-7): a later change through the kit moves it, and created_at stays.
	before := time.Now().Unix()
	admin := useradmin.New(db, roles(t), discard)
	if err := admin.SetDisabled(context.Background(), useradmin.HostOperator, opsID, true); err != nil {
		t.Fatal(err)
	}
	var created, updated int64
	if err := db.Reader().QueryRow(`SELECT created_at, updated_at FROM users WHERE id = $1`, opsID).Scan(&created, &updated); err != nil {
		t.Fatal(err)
	}
	if created != 1796115611 || updated < before {
		t.Errorf("after disabling: created_at %d, updated_at %d; want 1796115611 and at least %d", created, updated, before)
	}
}

func TestIssuerMismatchRefused(t *testing.T) {
	for name, issuer := range map[string]string{
		"another provider":    "https://auth.other.example",
		"a trailing slash":    fixtureIssuer + "/",
		"no OIDC_ISSUER set":  "",
		"another letter case": "https://Auth.legacy.example",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("OIDC_ISSUER", issuer)
			db, out, err := runImport(t, legacy.New(), legacyCopy(t, usersFixture))
			if refusalCode(err) != importer.CodeCheckFailed {
				t.Fatalf("import: %v, want %s", err, importer.CodeCheckFailed)
			}
			want := []importer.Problem{{Code: "issuer", ID: daveID}, {Code: "issuer", ID: aliceID}, {Code: "issuer", ID: carolID}}
			for _, p := range want {
				if !slices.Contains(out.Problems, p) {
					t.Errorf("problems %v, want %v", out.Problems, want)
				}
			}
			assertNothingWritten(t, db)
		})
	}
	// The messages fixture has no identity, so no issuer to compare.
	t.Setenv("OIDC_ISSUER", "")
	if _, _, err := runImport(t, legacy.New(), legacyCopy(t, messagesFixture)); err != nil {
		t.Errorf("messages without OIDC_ISSUER: %v", err)
	}
}

// stubDirectory answers every person as found, in sso_people and the tenant's group, with the role admin, and records
// whom it was asked about.
type stubDirectory struct {
	mu    sync.Mutex
	asked []string
}

func (d *stubDirectory) Probe(context.Context) error { return nil }

func (d *stubDirectory) Resolve(_ context.Context, p ldap.Person) (ldap.Answer, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.asked = append(d.asked, p.UserID)
	return ldap.Answer{Found: true, EntryUUID: "entry-" + p.UserID, UID: "uid-" + p.UserID, InPeople: true, InTenant: true,
		Roles: []string{"admin"}}, nil
}

func TestDisabledUsersGetNoDirectoryRoles(t *testing.T) {
	dir := &stubDirectory{}
	db, out, err := runImportIn(t, t.TempDir(), legacy.New(), legacyCopy(t, usersFixture), dir)
	if err != nil {
		t.Fatalf("import: %v %v", err, out.Problems)
	}
	r := db.Reader()
	// dave is disabled with a single sign-on identity: no role at all, resolved again before re-enabling (§7.2).
	if got := quoted(t, r, `SELECT user_id, role FROM directory_roles ORDER BY user_id`); fmt.Sprint(got) != fmt.Sprint([][]string{{aliceID, "admin"}, {carolID, "admin"}}) {
		t.Errorf("directory_roles %v, want alice's and carol's", got)
	}
	// bob is disabled with no identity: his assignment is kept (OQ-19).
	want := [][]string{{opsID, "admin"}, {alice2ID, "admin"}, {bobID, "admin"}, {adminID, "admin"}}
	if got := quoted(t, r, `SELECT user_id, role FROM assignments ORDER BY user_id`); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("assignments %v, want %v", got, want)
	}
	if n := scalar[int](t, r, `SELECT count(*) FROM directory_roles WHERE user_id = $1`, daveID) +
		scalar[int](t, r, `SELECT count(*) FROM assignments WHERE user_id = $1`, daveID); n != 0 {
		t.Errorf("dave holds %d roles, want none", n)
	}
	// The directory pre-flight resolves only the enabled directory users.
	slices.Sort(dir.asked)
	if fmt.Sprint(dir.asked) != fmt.Sprint([]string{aliceID, carolID}) {
		t.Errorf("the directory was asked about %v, want alice and carol", dir.asked)
	}
}
