// Command legacy-source builds the legacy sources scripts/import-smoke.sh and scripts/soak.sh import, from the
// committed fixtures (testdata/legacy, written by the legacy code), never from real data. The scripts build it static
// and run it in the API image as uid 10001 over Docker volumes, since the image has no shell and CI no sqlite3.
//
//	legacy-source combine <messages.db> <users.db> <out.db>   the messages fixture with the users fixture's users,
//	                                                          identities and sessions: one schema_version 2 source
//	legacy-source fill <db>                                   grown to the legacy limits, as the importer's memory test
//	legacy-source counts <db>                                 "rows <table>: <n>" for the tables the import carries
//	legacy-source schema-version <db> <n>                     sets schema_version (source_unknown)
//	legacy-source change <db>                                 changes one value (source_changed)
//	legacy-source size <file>                                 the file's size in bytes
//	legacy-source ls <dir>                                    the directory's entries, one a line
//
// It prints counts and file names only.
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/store/sqlite"

	"github.com/davcs86/commsgun/api/internal/constants"
)

// carried are the legacy tables the import copies row for row (api/internal/legacy carried), then the user tables.
var carried = []string{"requests", "messages", "attempts", "rate_counters", "provider_pauses", "users", "identities"}

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "legacy-source:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	usage := errors.New("usage: legacy-source combine <messages.db> <users.db> <out.db> | fill <db> | counts <db> | " +
		"schema-version <db> <n> | change <db> | size <file> | ls <dir>")
	if len(args) == 0 {
		return usage
	}
	switch cmd, rest := args[0], args[1:]; {
	case cmd == "combine" && len(rest) == 3:
		return combine(ctx, rest[0], rest[1], rest[2])
	case cmd == "fill" && len(rest) == 1:
		return withDB(ctx, rest[0], func(w *sql.DB) error { return fill(ctx, w, out) })
	case cmd == "counts" && len(rest) == 1:
		return withDB(ctx, rest[0], func(w *sql.DB) error { return counts(ctx, w, out) })
	case cmd == "schema-version" && len(rest) == 2:
		n, err := strconv.Atoi(rest[1])
		if err != nil {
			return usage
		}
		return withDB(ctx, rest[0], func(w *sql.DB) error {
			_, err := w.ExecContext(ctx, `UPDATE schema_version SET version = $1`, n)
			return err
		})
	case cmd == "change" && len(rest) == 1:
		return withDB(ctx, rest[0], func(w *sql.DB) error {
			res, err := w.ExecContext(ctx, `UPDATE provider_pauses SET until = until + 1`)
			if err != nil {
				return err
			}
			if n, err := res.RowsAffected(); err != nil || n == 0 {
				return errors.Join(err, errors.New("change: no provider_pauses row to change"))
			}
			return nil
		})
	case cmd == "size" && len(rest) == 1:
		st, err := os.Stat(rest[0])
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, st.Size())
		return err
	case cmd == "ls" && len(rest) == 1:
		entries, err := os.ReadDir(rest[0])
		if err != nil {
			return err
		}
		for _, e := range entries {
			fmt.Fprintln(out, e.Name())
		}
		return nil
	}
	return usage
}

// withDB opens path as the legacy store opened it (WAL), runs fn, then checkpoints the WAL into the file, as closing
// the legacy store does, so the source is one file.
func withDB(ctx context.Context, path string, fn func(w *sql.DB) error) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	w, r, err := sqlite.Open(ctx, path)
	if err != nil {
		return err
	}
	err = fn(w)
	if err == nil {
		_, err = w.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	}
	return errors.Join(err, r.Close(), w.Close())
}

// combine copies the messages fixture to out and adds the users fixture's users, identities and sessions.
func combine(ctx context.Context, messages, users, out string) error {
	if err := copyFile(messages, out); err != nil {
		return err
	}
	abs, err := filepath.Abs(users)
	if err != nil {
		return err
	}
	return withDB(ctx, out, func(w *sql.DB) error {
		// One connection: ATTACH holds for the connection it ran on.
		conn, err := w.Conn(ctx)
		if err != nil {
			return err
		}
		defer conn.Close()
		// immutable: the fixture is read in place and nothing is written beside it.
		if _, err := conn.ExecContext(ctx, `ATTACH DATABASE $1 AS u`, "file:"+abs+"?mode=ro&immutable=1"); err != nil {
			return err
		}
		for _, t := range []string{"users", "identities", "sessions"} {
			if _, err := conn.ExecContext(ctx, `INSERT INTO main.`+t+` SELECT * FROM u.`+t); err != nil {
				return fmt.Errorf("combine %s: %w", t, err)
			}
		}
		_, err = conn.ExecContext(ctx, `DETACH DATABASE u`)
		return err
	})
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	o, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(o, in)
	return errors.Join(err, o.Close())
}

// fill adds the largest queue the legacy limits allow, as api/internal/legacy/memory_test.go's fillToLimits writes it:
// MaxQueueDepth messages of MaxBodyBytes, MaxRecipients a request, MaxAttempts-1 attempts each, the first message of
// each request sending, the rest queued. Its ids cannot meet the fixtures' (random UUIDs).
func fill(ctx context.Context, w *sql.DB, out io.Writer) error {
	subject := strings.Repeat("s", constants.SubjectMaxLen)
	text := strings.Repeat("t", (constants.MaxBodyBytes-len(subject))/2)
	html := strings.Repeat("h", constants.MaxBodyBytes-len(subject)-len(text))
	attemptMessage := strings.Repeat("a", constants.AttemptMessageMaxLen)
	base := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC).UnixMilli()
	const requestsPerTx = 10
	var requests, messages, attempts int64
	for req := 0; messages < constants.MaxQueueDepth; {
		tx, err := w.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		for range requestsPerTx {
			reqID := fmt.Sprintf("00000000-0000-4000-8000-%012d", req)
			key := fmt.Sprintf("%0*d", constants.IdempotencyKeyMaxLen, req)
			hash := sha256.Sum256([]byte(key))
			at := base + int64(req)*1000
			if _, err := tx.ExecContext(ctx, `INSERT INTO requests VALUES ($1, 'xstockstrat', $2, $3, $4)`, reqID, key, hash[:], at); err != nil {
				return errors.Join(err, tx.Rollback())
			}
			requests++
			for n := range constants.MaxRecipients {
				id := fmt.Sprintf("11111111-1111-4111-8111-%06d%06d", req, n)
				state, locked := "queued", any(nil)
				if n == 0 {
					state, locked = "sending", at+constants.LeaseDuration.Milliseconds()
				}
				_, err := tx.ExecContext(ctx, `INSERT INTO messages VALUES ($1, $2, 'xstockstrat', 'email', $3, 'Load <load@legacy.example>',
					$4, NULL, $5, 'provider_unavailable', 'resend', NULL, $6, $7, $8, 'reply@legacy.example', NULL, $9, $10, $10,
					NULL, NULL, $11, $12, $13, NULL, 0, '192.0.2.10')`,
					id, reqID, fmt.Sprintf("r%06d-%02d@legacy.example", req, n), state, constants.MaxAttempts-1, subject, text, html,
					constants.MaxBodyBytes, at, at+constants.MaxSendWindow.Milliseconds(), at+constants.BackoffMax.Milliseconds(), locked)
				if err != nil {
					return errors.Join(err, tx.Rollback())
				}
				for a := 1; a < constants.MaxAttempts; a++ {
					_, err := tx.ExecContext(ctx, `INSERT INTO attempts VALUES ($1, $2, $3, 1500, 'retryable', 'provider_unavailable', 503,
						'internal_server_error', $4)`, id, a, at+int64(a)*1000, attemptMessage)
					if err != nil {
						return errors.Join(err, tx.Rollback())
					}
					attempts++
				}
				messages++
			}
			req++
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(out, "added requests: %d\nadded messages: %d\nadded attempts: %d\n", requests, messages, attempts)
	return err
}

// counts prints the rows of each table the import carries.
func counts(ctx context.Context, w *sql.DB, out io.Writer) error {
	for _, t := range carried {
		var n int64
		if err := w.QueryRowContext(ctx, `SELECT count(*) FROM `+t).Scan(&n); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "rows %s: %d\n", t, n); err != nil {
			return err
		}
	}
	return nil
}
