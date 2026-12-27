package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/password"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/internal/worker"
	"github.com/davcs86/commsgun/api/tools/record-goldens/golden"
)

// fixturePassword is every fixture user's password: a test value, documented in testdata/legacy/README.md.
const fixturePassword = "legacy-fixture-password-not-a-secret"

// fixtureT0 is the fake clock's reading when each fixture starts.
var fixtureT0 = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

type fixtureEnv struct {
	ctx context.Context
	st  *store.Store
	clk *clock.Fake
}

var fixtures = []struct {
	name string
	fill func(fixtureEnv) error
}{
	{"commsgun-v2-empty.db", func(fixtureEnv) error { return nil }},
	{"commsgun-v2-messages.db", fillMessages},
	{"commsgun-v2-users.db", fillUsers},
}

// writeFixtures writes each fixture with today's store code; ids come from a ChaCha8 stream seeded by the file name,
// so they are the same on every run, and logical.sha256 lists each file's golden.LogicalSum.
func writeFixtures(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	defer uuid.SetRand(nil)
	var sums strings.Builder
	for _, f := range fixtures {
		seed := sha256.Sum256([]byte(f.name))
		uuid.SetRand(rand.NewChaCha8(seed))
		if err := writeFixture(filepath.Join(dir, f.name), f.fill); err != nil {
			return fmt.Errorf("%s: %w", f.name, err)
		}
		sum, err := golden.LogicalSum(filepath.Join(dir, f.name))
		if err != nil {
			return err
		}
		fmt.Fprintf(&sums, "%s  %s\n", sum, f.name)
	}
	return os.WriteFile(filepath.Join(dir, "logical.sha256"), []byte(sums.String()), 0o644)
}

func writeFixture(dst string, fill func(fixtureEnv) error) error {
	tmp, err := os.MkdirTemp("", "commsgun-fixture-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	st, err := store.Open(tmp)
	if err != nil {
		return err
	}
	db := filepath.Join(tmp, "commsgun.db")
	if err := execFile(db, addKitColumns); err != nil {
		st.Close()
		return err
	}
	if err := fill(fixtureEnv{ctx: context.Background(), st: st, clk: clock.NewFake(fixtureT0)}); err != nil {
		st.Close()
		return err
	}
	if err := execFile(db, dropKitColumns); err != nil {
		st.Close()
		return err
	}
	// Closing the last connection checkpoints the WAL into commsgun.db and removes it.
	if err := st.Close(); err != nil {
		return err
	}
	for _, side := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(filepath.Join(tmp, "commsgun.db"+side)); err == nil {
			return fmt.Errorf("commsgun.db%s left after close", side)
		}
	}
	if err := checkVersion(db); err != nil {
		return err
	}
	return copyFile(db, dst)
}

// Today's store code writes what migration 0002 added, which a legacy file must not hold.
const (
	addKitColumns = `CREATE TABLE providers (channel TEXT, id TEXT, turn INTEGER, enabled INTEGER, updated_at INTEGER);
		ALTER TABLE messages ADD COLUMN pinned_until INTEGER;
		ALTER TABLE attempts ADD COLUMN provider TEXT`
	dropKitColumns = `ALTER TABLE attempts DROP COLUMN provider;
		ALTER TABLE messages DROP COLUMN pinned_until;
		DROP TABLE providers`
)

func execFile(path, stmts string) error {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(stmts)
	return err
}

func checkVersion(path string) error {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	var v int
	if err := db.QueryRow(`SELECT version FROM schema_version`).Scan(&v); err != nil {
		return err
	}
	if v != 2 {
		return fmt.Errorf("schema_version %d, want 2", v)
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func half() float64 { return 0.5 }

const (
	resendID = "resend"
	// limits as the edge's email provider entry might set them; only the fixture's rate_counters show them
	providerPerMinute = 100
	providerPerDay    = 1000
)

// enqueue queues one request through store.Enqueue, as the enqueue path would.
func (e fixtureEnv) enqueue(app, key string, ch model.Channel, rcpts []string, in store.EnqueueInput) ([]string, error) {
	now := e.clk.Now()
	in.App, in.Channel, in.IdempotencyKey, in.Recipients = app, ch, key, rcpts
	in.BodyHash = sha256.Sum256([]byte(app + "/" + key))
	if in.ExpiresAt.IsZero() {
		in.ExpiresAt = now.Add(constants.MaxSendWindow)
	}
	in.SourceIP = "192.0.2.10"
	in.PerMinute, in.PerDay = 100, 1000
	if ch == model.ChannelEmail {
		in.Provider = resendID
	} else {
		in.Held = true
	}
	res, err := e.st.Enqueue(e.ctx, now, in)
	return res.MessageIDs, err
}

// claim reserves the provider and claims the one due email message, which must be want.
func (e fixtureEnv) claim(want string) error {
	now := e.clk.Now()
	ok, _, _, err := e.st.ProviderReserve(e.ctx, now, model.ChannelEmail, resendID, time.Time{},
		model.Limits{PerMinute: providerPerMinute, PerDay: providerPerDay})
	if err != nil || !ok {
		return fmt.Errorf("provider reserve: ok=%v err=%v", ok, err)
	}
	got, err := e.st.ClaimDue(e.ctx, now, 1, model.ChannelEmail, resendID)
	if err != nil {
		return err
	}
	if len(got) != 1 || got[0].ID != want {
		return fmt.Errorf("claimed %d messages, not the expected one", len(got))
	}
	return nil
}

// attempt records r for id, which has made `made` attempts so far, as the worker would.
func (e fixtureEnv) attempt(id string, made int, r provider.SendResult) error {
	now := e.clk.Now()
	var firstPoll time.Time
	if r.Outcome == provider.Accepted {
		firstPoll = now.Add(constants.PollSchedule[0])
	}
	_, err := e.st.RecordAttempt(e.ctx, now, id, r, now.Add(-120*time.Millisecond), worker.Backoff(made+1, half), firstPoll, false)
	return err
}

func (e fixtureEnv) tick() { e.clk.Advance(time.Second) }

var (
	retryable = provider.SendResult{Outcome: provider.Retryable, ErrorType: model.ErrProviderUnavailable, Status: 503,
		ProviderError: "internal_server_error", Message: "provider unavailable"}
	permanent = provider.SendResult{Outcome: provider.Permanent, ErrorType: model.ErrInvalidRecipient, Status: 422,
		ProviderError: "validation_error", Message: "Invalid `to` field: [redacted]"}
)

func accepted(id string) provider.SendResult {
	return provider.SendResult{Outcome: provider.Accepted, ProviderID: id, Status: 200}
}

func emailInput(sender, subject string) store.EnqueueInput {
	return store.EnqueueInput{Sender: sender, Subject: subject, Text: "Legacy fixture text.", HTML: "<p>Legacy fixture html.</p>"}
}

// fillMessages leaves every state with its attempts, a held SMS, two recipients, an SMTP key and a pause. ClaimDue
// takes the oldest due message, so each claimed one is finished before the next is queued.
func fillMessages(e fixtureEnv) error {
	const xs, ops = "Alerts <alerts@legacy.example>", "ops@legacy.example"
	one := func(app, key, rcpt, sender, subject string) (string, error) {
		ids, err := e.enqueue(app, key, model.ChannelEmail, []string{rcpt}, emailInput(sender, subject))
		if err != nil {
			return "", err
		}
		e.tick()
		return ids[0], nil
	}

	// failed after MaxAttempts retryable attempts, each after its backoff
	id, err := one("xstockstrat", "legacy-failed-retries", "retries@legacy.example", xs, "Failed after retries")
	if err != nil {
		return err
	}
	for n := range constants.MaxAttempts {
		if err := e.claim(id); err != nil {
			return err
		}
		if err := e.attempt(id, n, retryable); err != nil {
			return err
		}
		e.clk.Advance(worker.Backoff(n+1, half) + time.Second)
	}

	// failed by a permanent answer
	if id, err = one("xstockstrat", "legacy-failed-permanent", "permanent@legacy.example", xs, "Failed permanently"); err != nil {
		return err
	}
	if err := e.claim(id); err != nil {
		return err
	}
	if err := e.attempt(id, 0, permanent); err != nil {
		return err
	}
	e.tick()

	// sent, then each poll outcome: sent (still polling), delivered, bounced, complained, failed (rejected)
	polls := []struct {
		key string
		st  provider.DeliveryStatus
	}{{"legacy-sent", provider.Pending}, {"legacy-delivered", provider.Delivered}, {"legacy-bounced", provider.Bounced},
		{"legacy-complained", provider.Complained}, {"legacy-failed-rejected", provider.Rejected}}
	for i, p := range polls {
		if id, err = one("xstockstrat", p.key, strings.TrimPrefix(p.key, "legacy-")+"@legacy.example", ops, "Polled "+p.key); err != nil {
			return err
		}
		if err := e.claim(id); err != nil {
			return err
		}
		if err := e.attempt(id, 0, accepted(fmt.Sprintf("re_legacy_%d", i+1))); err != nil {
			return err
		}
		e.clk.Advance(constants.PollSchedule[0])
		if err := e.st.RecordPoll(e.ctx, e.clk.Now(), id, p.st); err != nil {
			return err
		}
		e.tick()
	}

	// expired: its expires_at passes while queued
	in := emailInput(ops, "Expired")
	in.ExpiresAt = e.clk.Now().Add(time.Minute)
	if _, err := e.enqueue("ops", "legacy-expired", model.ChannelEmail, []string{"expired@legacy.example"}, in); err != nil {
		return err
	}
	e.clk.Advance(2 * time.Minute)
	if n, err := e.st.ExpireDue(e.ctx, e.clk.Now()); err != nil || n != 1 {
		return fmt.Errorf("expire: n=%d err=%v", n, err)
	}
	e.tick()

	// queued after one retryable attempt (next_attempt_at ahead)
	if id, err = one("xstockstrat-staging", "legacy-queued-retry", "retry@legacy.example", xs, "Queued for retry"); err != nil {
		return err
	}
	if err := e.claim(id); err != nil {
		return err
	}
	if err := e.attempt(id, 0, retryable); err != nil {
		return err
	}
	e.tick()

	// sending: claimed, lease held
	if id, err = one("xstockstrat-staging", "legacy-sending", "sending@legacy.example", xs, "Sending"); err != nil {
		return err
	}
	if err := e.claim(id); err != nil {
		return err
	}
	e.tick()

	// queued: fresh, two recipients; an SMTP submission (namespace smtp, its key the Message-ID's hash); a held SMS
	if _, err := e.enqueue("xstockstrat", "legacy-queued-two", model.ChannelEmail,
		[]string{"first@legacy.example", "second@legacy.example"}, emailInput(xs, "Queued for two")); err != nil {
		return err
	}
	e.tick()
	mid := sha256.Sum256([]byte("<legacy-reset@legacy.example>"))
	smtpIn := store.EnqueueInput{Sender: "Authelia <authelia@legacy.example>", Subject: "Reset your password",
		Text: "Legacy reset link text.", ReplyTo: "Support <support@legacy.example>",
		ExpiresAt: e.clk.Now().Add(time.Hour)}
	if _, err := e.enqueue("authelia", "smtp/"+hex.EncodeToString(mid[:]), model.ChannelEmail,
		[]string{"user@legacy.example"}, smtpIn); err != nil {
		return err
	}
	e.tick()
	if _, err := e.enqueue("xstockstrat", "legacy-sms-held", model.ChannelSMS, []string{"+15550100001"},
		store.EnqueueInput{SMSBody: "Legacy fixture SMS."}); err != nil {
		return err
	}
	e.tick()

	// a provider pause, as a 429 rate limit would leave
	return e.st.PauseProvider(e.ctx, model.ChannelEmail, resendID, time.Time{}, e.clk.Now().Add(30*time.Second), provider.PauseRateLimit)
}

const fixtureIssuer = "https://auth.legacy.example"

// fillUsers: local, OIDC-linked and disabled accounts, and names the kit's rename rule must change (a leading '.',
// '_' or '-'; one colliding with a kept name after the strip). Two sessions, which the import does not carry.
func fillUsers(e fixtureEnv) error {
	h := password.NewHasher(password.Default(), constants.PasswordHashConcurrency)
	hash := func() (string, error) { return h.Hash(e.ctx, fixturePassword) }
	type acct struct {
		name     string
		subject  string // OIDC subject at fixtureIssuer, or none
		disabled bool
		session  model.SessionKind
	}
	accts := []acct{
		{name: "admin", session: model.KindLocal},
		{name: "alice", subject: "sub-alice", session: model.KindOIDC},
		{name: "bob", disabled: true},
		{name: "dave", subject: "sub-dave", disabled: true},
		{name: "_alice"},
		{name: ".ops"},
		{name: "-carol.sso", subject: "sub-carol"},
	}
	for i, a := range accts {
		phc, err := hash()
		if err != nil {
			return err
		}
		var u store.User
		if i == 0 {
			u, err = e.st.CreateFirstUser(e.ctx, e.clk.Now(), a.name, phc)
		} else {
			u, err = e.st.AddUser(e.ctx, e.clk.Now(), a.name, phc)
		}
		if err != nil {
			return fmt.Errorf("user %d: %w", i, err)
		}
		e.tick()
		if a.subject != "" {
			if err := e.st.Link(e.ctx, e.clk.Now(), u.ID, fixtureIssuer, a.subject); err != nil {
				return err
			}
			e.tick()
		}
		if a.session != "" {
			tok := sha256.Sum256([]byte("legacy-fixture-session-" + a.name))
			if _, err := e.st.CreateSession(e.ctx, e.clk.Now(), u.ID, a.session, tok); err != nil {
				return err
			}
			e.tick()
		}
		if a.disabled {
			if err := e.st.SetDisabled(e.ctx, e.clk.Now(), a.name, true); err != nil {
				return err
			}
			e.tick()
		}
	}
	return nil
}

// verifyPasswords checks every users.password_hash in path against fixturePassword with the repo's password package.
func verifyPasswords(path string) error {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&immutable=1")
	if err != nil {
		return err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT password_hash FROM users ORDER BY rowid`)
	if err != nil {
		return err
	}
	defer rows.Close()
	h := password.NewHasher(password.Default(), constants.PasswordHashConcurrency)
	for rows.Next() {
		var phc string
		if err := rows.Scan(&phc); err != nil {
			return err
		}
		ok, err := h.Verify(context.Background(), fixturePassword, phc)
		if err != nil || !ok {
			return fmt.Errorf("%s: a password hash does not verify", filepath.Base(path))
		}
	}
	return rows.Err()
}
