package legacy_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/store/sqlite"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/legacy"
)

// fillToLimits writes the largest queue the legacy limits allow (MaxQueueDepth messages of MaxBodyBytes, MaxRecipients
// a request, MaxAttempts-1 attempts each) into the legacy copy in dir, and returns the messages.
func fillToLimits(t testing.TB, dir string) int64 {
	t.Helper()
	ctx := context.Background()
	w, r, err := sqlite.Open(ctx, filepath.Join(dir, srcFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close(); _ = w.Close() }()
	subject := strings.Repeat("s", constants.SubjectMaxLen)
	text := strings.Repeat("t", (constants.MaxBodyBytes-len(subject))/2)
	html := strings.Repeat("h", constants.MaxBodyBytes-len(subject)-len(text))
	attemptMessage := strings.Repeat("a", constants.AttemptMessageMaxLen)
	base := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC).UnixMilli()
	const requestsPerTx = 10
	var messages int64
	for req := 0; messages < constants.MaxQueueDepth; {
		tx, err := w.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		for range requestsPerTx {
			reqID := fmt.Sprintf("00000000-0000-4000-8000-%012d", req)
			key := fmt.Sprintf("%0*d", constants.IdempotencyKeyMaxLen, req)
			hash := sha256.Sum256([]byte(key))
			at := base + int64(req)*1000
			if _, err := tx.Exec(`INSERT INTO requests VALUES ($1, 'xstockstrat', $2, $3, $4)`, reqID, key, hash[:], at); err != nil {
				t.Fatal(err)
			}
			for n := range constants.MaxRecipients {
				id := fmt.Sprintf("11111111-1111-4111-8111-%06d%06d", req, n)
				state, locked := "queued", any(nil)
				if n == 0 {
					state, locked = "sending", at+constants.LeaseDuration.Milliseconds()
				}
				_, err := tx.Exec(`INSERT INTO messages VALUES ($1, $2, 'xstockstrat', 'email', $3, 'Load <load@legacy.example>',
					$4, NULL, $5, 'provider_unavailable', 'resend', NULL, $6, $7, $8, 'reply@legacy.example', NULL, $9, $10, $10,
					NULL, NULL, $11, $12, $13, NULL, 0, '192.0.2.10')`,
					id, reqID, fmt.Sprintf("r%06d-%02d@legacy.example", req, n), state, constants.MaxAttempts-1, subject, text, html,
					constants.MaxBodyBytes, at, at+constants.MaxSendWindow.Milliseconds(), at+constants.BackoffMax.Milliseconds(), locked)
				if err != nil {
					t.Fatal(err)
				}
				for a := 1; a < constants.MaxAttempts; a++ {
					_, err := tx.Exec(`INSERT INTO attempts VALUES ($1, $2, $3, 1500, 'retryable', 'provider_unavailable', 503,
						'internal_server_error', $4)`, id, a, at+int64(a)*1000, attemptMessage)
					if err != nil {
						t.Fatal(err)
					}
				}
				messages++
			}
			req++
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	for _, stmt := range []string{
		`INSERT INTO rate_counters VALUES ('app:xstockstrat:email', 'day', 1796083200000, 10000),
			('provider:email:resend', 'day', 1796083200000, 10000), ('provider:email:resend', 'minute', 1796115600000, 100)`,
		`INSERT INTO provider_pauses VALUES ('provider:email:resend', 1796115660000, 'rate_limit')`,
		`PRAGMA wal_checkpoint(TRUNCATE)`,
	} {
		if _, err := w.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	info, err := os.Stat(filepath.Join(dir, srcFile))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("fixture: %d messages, %d bytes", messages, info.Size())
	return messages
}

// statusBytes reads a kB field of /proc/self/status.
func statusBytes(field string) (int64, error) {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0, err
	}
	for line := range strings.Lines(string(b)) {
		if v, ok := strings.CutPrefix(line, field+":"); ok {
			kb, err := strconv.ParseInt(strings.TrimSuffix(strings.TrimSpace(v), " kB"), 10, 64)
			return kb << 10, err
		}
	}
	return 0, fmt.Errorf("no %s in /proc/self/status", field)
}

// TestImportOfMaxSizeFixtureUnderBudget measures the process's resident set, which holds SQLite's own memory (outside
// the Go heap) as well as Go's, from before the kit database opens until the import's marker is written.
func TestImportOfMaxSizeFixtureUnderBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("generates a 2.5 GiB fixture; CI runs it without -short")
	}
	if raceBuild() {
		runWithoutRace(t)
		return
	}
	from := legacyCopy(t, emptyFixture)
	messages := fillToLimits(t, from)

	runtime.GC()
	debug.FreeOSMemory()
	start, err := statusBytes("VmRSS")
	if err != nil {
		t.Skipf("no resident set to measure: %v", err)
	}
	reset := os.WriteFile("/proc/self/clear_refs", []byte("5"), 0) // resets VmHWM to the current RSS
	var mu sync.Mutex
	var sampled, goPeak int64
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		s := []metrics.Sample{{Name: "/memory/classes/total:bytes"}}
		for {
			metrics.Read(s)
			rss, _ := statusBytes("VmRSS")
			mu.Lock()
			sampled, goPeak = max(sampled, rss), max(goPeak, int64(s[0].Value.Uint64()))
			mu.Unlock()
			select {
			case <-done:
				return
			case <-time.After(5 * time.Millisecond):
			}
		}
	})
	began := time.Now()
	_, out, err := runImport(t, legacy.New(), from)
	took := time.Since(began)
	close(done)
	wg.Wait()
	peak := sampled
	if hwm, err := statusBytes("VmHWM"); reset == nil && err == nil {
		peak = max(peak, hwm)
	}
	t.Logf("import of %d messages took %s; peak RSS %.1f MiB (%.1f MiB at the start; VmHWM reset: %v), Go runtime peak %.1f MiB",
		messages, took.Round(time.Second), float64(peak)/(1<<20), float64(start)/(1<<20), reset == nil, float64(goPeak)/(1<<20))
	if err != nil {
		t.Fatalf("import: %v %v", err, out.Problems)
	}
	attempts := messages * (constants.MaxAttempts - 1)
	if out.Counts["messages"] != messages || out.Counts["requests"] != messages/constants.MaxRecipients || out.Counts["attempts"] != attempts {
		t.Errorf("counts %v, want %d messages in %d requests with %d attempts", out.Counts, messages, messages/constants.MaxRecipients, attempts)
	}
	if peak >= constants.ImportPeakMaxBytes {
		t.Errorf("peak RSS %d bytes, over the %d budget", peak, constants.ImportPeakMaxBytes)
	}
}

// raceBuild reports a test binary built with -race: its detector slows SQLite's transpiled code past the test's
// timeout, and its shadow memory is no part of the image's resident set.
func raceBuild() bool {
	bi, ok := debug.ReadBuildInfo()
	return ok && slices.ContainsFunc(bi.Settings, func(s debug.BuildSetting) bool { return s.Key == "-race" && s.Value == "true" })
}

// runWithoutRace runs t in this package's test binary built as the image builds the API, without -race.
func runWithoutRace(t *testing.T) {
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("no go command to build the test without -race: %v", err)
	}
	bin := filepath.Join(t.TempDir(), "legacy.test")
	if out, err := exec.Command(gobin, "test", "-c", "-race=false", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build without -race: %v\n%s", err, out)
	}
	args := []string{"-test.run=^" + t.Name() + "$", "-test.v"}
	if d, ok := t.Deadline(); ok {
		args = append(args, "-test.timeout="+time.Until(d).Round(time.Second).String())
	}
	out, err := exec.Command(bin, args...).CombinedOutput()
	t.Logf("without -race:\n%s", out)
	if err != nil || !strings.Contains(string(out), "--- PASS: "+t.Name()) {
		t.Fatalf("the test without -race: %v", err)
	}
}
