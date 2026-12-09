# Provider readiness review fixes (review-1, round 1) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Close review-1's FIX items F1–F5 on merged #19: guard every provider-instance-id site with a test where the id differs from the type name, make the channel/state enumerations copy-safe, refuse an empty instance id, and two test/naming nits. Wire, config and stored data stay byte-identical.

**Architecture:** One new package-`main` test drives a hand-built instance `{ID: "primary", Name: "fake"}` through the real `buildProviders`, `worker.New`, `enqueue.Submit`, `Worker.Tick`, `Poller.Tick`, `Store.Overview` and `Store.Backlog`, and asserts the id (never the name) at each of 14 sites; each site's reversion to the name is recorded with its failure text. The rest are local edits: `model` enumerations become functions over unexported slices, `buildProviders` refuses an empty id, one test drops a literal, one local is renamed.

**Tech Stack:** Go 1.27 (`api/`, modernc sqlite, `log/slog`). No UI change.

**Spec:** `docs/superpowers/specs/2026-12-09-provider-readiness-cleanup-design.md` (its non-goals still bind).
**Triage (the design for this round):** `/tmp/claude-0/s/572822288849/scratchpad/review/cg/triage-1.md`: implement exactly FIX F1–F5, nothing from DEFER. Source review: `/tmp/claude-0/s/572822288849/scratchpad/review/cg/review-1.md` (I1, M4, M2, M7, M8).

## Global Constraints

- Spec non-goals: no config shape change, no multi-provider config, no load balancing, no send-time provider choice, no edge contract change (ports, paths, env vars, response codes, admin JSON CG-01, image names), no migration (API-02), no change to log line shape.
- "No byte of the wire, the config or the stored data changes." `config.Load` keeps deriving `ID: rp.Name` (`api/internal/config/config.go:310`); do not touch it.
- "The existing handler, store and e2e tests pass without edits to expected bodies." Adding an `ID` to a hand-built `config.ProviderCfg` fixture is allowed; changing an asserted body, status or error text is not.
- F3: "Must not change any pinned error text" (e.g. `providers.email: unknown provider "smtp"`, `TestProviderErrorTextPinned`).
- F2: "Order and behaviour stay identical": `Channels()` is `[email sms]`, `States()` is `[queued sending sent delivered bounced complained failed expired]`.
- F5: "a pure rename".
- CLAUDE.md Rule 2 (durations only in `constants.go`), Rule 4 (no secret, body, subject, address or raw error text in logs/errors), Rule 7 (comments state constraints only, at most 2 lines). API-07: no new interface, never mock `*store.Store`.
- Commit only locally on branch `ccr-e44f237b-t1bku0`; never push. Every commit message ends with exactly these two lines:
  ```
  Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
  Claude-Session: https://claude.ai/code/session_01NpS3HSgjwqKwRaS5wGhkd1
  ```
- Run Go as `GOTOOLCHAIN=auto go …` in this sandbox; staticcheck as in CLAUDE.md (`GOTOOLCHAIN=$(GOTOOLCHAIN=auto go env GOVERSION)`, i.e. go1.27.4), because staticcheck v0.8.2 otherwise builds on go1.26 and fails.

## Review Focus

1. **A message held for `no_provider`, released to an instance whose id ≠ type name.** Expected: `ReleaseHeld` stamps the id, and the worker then claims and sends it through that instance. Pinned by the `held release` assertion (stamp) and the `held message dispatch` assertion (`provider:state` is `primary:sent`, and the primary instance's provider has made 2 sends) in `TestInstanceIDDiffersFromTypeName` (Task 4).
2. **Shutdown mid-send on such an instance.** Expected: the reservation is returned to the id's scope (counts back to 0). Pinned by the `shutdown release` assertion (Task 4).
3. **A hand-built `ProviderCfg` with no `ID` reaching `buildProviders`.** Expected: startup refuses with `providers.<channel>: empty provider instance id`, and the pinned unknown-type error is still the one reported for an unknown type. Pinned by `TestBuildProvidersRefusesEmptyInstanceID` and the unchanged `TestBuildProvidersUnknownType` (Task 3).
4. **A caller that writes into the enumeration it was given** (sorting, element write). Expected: validation and admin facet order are unaffected. Pinned by `TestEnumerationsAreCopies` (Task 2).
5. **Rows stored before this round** (`messages.provider='resend'`, `provider:email:resend`). Expected: unchanged handling under today's config, where ID = Name. Pinned by the existing `TestInstanceScopesByteIdentical` (`api/internal/worker/worker_test.go:762`), which must stay green unedited (Task 5).

## Rulings (judgment calls the triage leaves open)

- Ruling: F1's test lives in package `main` (`api/cmd/commsgun-api/instance_test.go`). Why: `buildProviders`, which makes the worker map and checker keys, is in `main`. Worker-package tests cannot reach it. Cost if wrong: the test sits in a different package. Coverage is the same.
- Ruling: there are 14 ID sites (table in Task 4). R4 guards the `dispatch` local `id` (`worker.go:153`) as one site; that one local feeds `HasDue`, `ProviderReserve`, `ClaimDue` and the `release` closure. R14 guards the `release` closure at `worker.go:167` reverted on its own (fix round 1, code review I1): the closure runs when the send deadline passes between `ExpireDue` and the claim, and the test reaches that deterministically by having the wrapped `Send` advance the fake clock by `constants.MaxSendWindow`, so the next message in the batch is claimed past its deadline, expired and released. One other `k.ID` use is excluded: the `instances()` sort by `ID` at `worker.go:146`, whose order cannot be observed with at most one instance per channel (multi-provider is a non-goal). Cost if wrong: a wrong sort key goes unnoticed until the multi-provider spec. Also excluded: the poller's lookup `InstanceKey{m.Channel, *m.Provider}` (`poller.go:72`), which reads the stored value and has no name in reach, though the test's `delivered` assertion still exercises it; `config.go:310` `ID: rp.Name`, the derivation the triage keeps; and `admin/probe.go#providerName` and Overview `ps.Name`, where the wire carries the type name (CG-01; M3 is deferred). Why: none of them selects a key from `ProviderCfg.ID`/`InstanceKey.ID`. Cost if wrong: a missed site stays unguarded until the multi-provider spec.
- Ruling: the throttle log's `"provider", k.ID` attribute counts as an ID site and is asserted by value. Why: it reads the id, and its line shape is unchanged. Cost if wrong: one assertion to delete.
- Ruling: F2 keeps the identifiers. `model.Channels()` and `model.States()` become functions returning `slices.Clone` of unexported `channels`/`states`. `LookupProviderType` still returns the table entry's own `Channels` slice. Why: the triage scopes F2 to the model arrays and the fake entry's aliasing. Cost if wrong: a caller writing into a looked-up type's `Channels` changes that table entry, and no caller does that today.
- Ruling: F3's check lives only in `main.go#buildProviders`, after the type lookup. Its text is `providers.%s: empty provider instance id`, matching the `providers.%s: …` style next to it. It is not in `newWorker`, and not in `config.buildProviders`, whose ID comes from a validated non-empty name. Why: `buildProviders` is the one place an instance is built. Lookup-first keeps the pinned `unknown provider "smtp"` result for the empty-ID fixture. Cost if wrong: a hand-built map passed straight to `worker.New` with an empty id still keys `provider:email:`.
- Ruling (amended in fix round 1, code review M1): F4 drops the `15*time.Second` pin outright, and the deadline check stays on `constants.StatusTimeout`. Tasks 1 Steps 3–4 first replaced it with `StatusTimeout != SendTimeout`; that equality coupled the two constants, which the triage did not ask for, so it was removed. Cost if wrong: nothing pins StatusTimeout's value to SendTimeout's.
- Ruling: F5 runs first (Task 1), so Task 4's reversion text names the renamed local `id`. Cost if wrong: none; the order is cosmetic.
- Ruling: smoke runs on images built from scratch copies of the Dockerfiles that trust the session proxy CA in the build stage only (`--build-context ccr=/root/.ccr`). The repo Dockerfiles stay untouched, and CI's `images` job checks the committed ones. Cost if wrong: smoke validated images whose build stage differed only by CA trust.
- Ruling: the plan opens no PR. The DEFER list goes into the final report for the PR body. Why: the hard limit is never push. Cost if wrong: none.

## File map

| File | Change | Task |
|---|---|---|
| `api/internal/worker/worker.go` | rename the `dispatch` local `name` → `id` | 1 |
| `api/internal/worker/poller_test.go:369-371` | drop the `15s` literal | 1 |
| `api/internal/model/model.go:16-19,34-37` | unexported slices + copy-returning functions | 2 |
| `api/internal/model/model_test.go` | call the functions; add `TestEnumerationsAreCopies` | 2 |
| `api/internal/admin/probe.go:69`, `api/internal/config/providers.go:33`, `api/internal/store/query_admin.go:511,514,573`, `api/cmd/commsgun-api/main_test.go:389` | `model.Channels` → `model.Channels()`, `model.States` → `model.States()` | 2 |
| `api/cmd/commsgun-api/main.go:214-218` | refuse an empty `pc.ID` | 3 |
| `api/cmd/commsgun-api/main_test.go` | fixture `ID = "resend"` at :489; add `TestBuildProvidersRefusesEmptyInstanceID` | 3 |
| `api/cmd/commsgun-api/instance_test.go` (new) | `TestInstanceIDDiffersFromTypeName` | 4 |

Image content: `api/` sources only (`main.go`, `model.go`, `providers.go`, `probe.go`, `query_admin.go`, `worker.go`). The UI image is unchanged.

---

### Task 1: F5 rename and F4 literal

**Files:**
- Modify: `api/internal/worker/worker.go:153-169` (`dispatch`)
- Modify: `api/internal/worker/poller_test.go:369-371` (`TestPollUsesStatusTimeout`)

**Interfaces:** none produced. Task 4's reversion R4 relies on the line `ch, id := k.Channel, k.ID`.

- [ ] **Step 1: Rename.** In `dispatch`, change `ch, name := k.Channel, k.ID` to `ch, id := k.Channel, k.ID` and replace the four uses of `name` in that function (`HasDue`, `ProviderReserve`, the `release` closure's `ProviderRelease`, `ClaimDue`) with `id`. Touch nothing else.
- [ ] **Step 2: Verify it is a pure rename.** Run `git diff -U0 api/internal/worker/worker.go | grep '^[-+]' | grep -v '^[-+][-+]' | cut -c2- | sed 's/\bname\b/id/g' | sort | uniq -u`. Expected: no output, because every changed line differs only by `name`→`id`.
- [ ] **Step 3: Replace the literal pin** in `TestPollUsesStatusTimeout`:

```go
	if constants.StatusTimeout != constants.SendTimeout {
		t.Fatalf("StatusTimeout = %v, want SendTimeout %v", constants.StatusTimeout, constants.SendTimeout)
	}
```

- [ ] **Step 4: Prove the pin still bites, then restore.** Run `cd api && sed -i 's/StatusTimeout        = 15 \* time.Second/StatusTimeout        = 16 * time.Second/' internal/constants/constants.go && GOTOOLCHAIN=auto go test ./internal/worker/ -run TestPollUsesStatusTimeout -count=1; git checkout -- internal/constants/constants.go`. Expected: `poller_test.go:370: StatusTimeout = 16s, want SendTimeout 15s`, then FAIL. Afterwards `git status --short api/internal/constants` prints nothing.
- [ ] **Step 5: Run the package.** `cd api && gofmt -l . && GOTOOLCHAIN=auto go test ./internal/worker/ -count=1`. Expected: `gofmt` prints nothing, then `ok  github.com/davcs86/commsgun/api/internal/worker`. Also `grep -n '15\*time.Second\|15 \* time.Second' internal/worker/poller_test.go` prints nothing.
- [ ] **Step 6: Commit** `api/internal/worker/worker.go api/internal/worker/poller_test.go` with the message `refactor(api): dispatch local names the instance id; StatusTimeout test drops the 15s literal` plus the two trailer lines.

---

### Task 2: F2 enumerations behind copy-returning functions

**Files:**
- Modify: `api/internal/model/model.go:16-19,34-37`
- Modify: `api/internal/model/model_test.go`
- Modify call sites: `api/internal/admin/probe.go:69`, `api/internal/config/providers.go:33`, `api/internal/store/query_admin.go:511,514,573`, `api/cmd/commsgun-api/main_test.go:389`

**Interfaces:**
- Produces: `func model.Channels() []model.Channel` and `func model.States() []model.State`. Each returns a fresh copy, in the same order as today. `Channel.Valid()` and `State.Valid()` are unchanged in behaviour and read the unexported `channels`/`states`.

- [ ] **Step 1: Write the failing test.** Append it to `model_test.go`, and change `TestEnumerations` to call `Channels()`/`States()` (4 places):

```go
func TestEnumerationsAreCopies(t *testing.T) {
	c, s := Channels(), States()
	c[0], s[0] = "x", "x"
	if Channels()[0] != ChannelEmail || States()[0] != StateQueued || !ChannelEmail.Valid() || !StateQueued.Valid() {
		t.Fatal("a caller's write reached the shared enumeration")
	}
}
```

- [ ] **Step 2: Run it and watch it fail.** `cd api && GOTOOLCHAIN=auto go test ./internal/model/`. Expected: a build failure, `invalid operation: cannot call Channels (variable of type []Channel): []Channel is not a function` (and the same for `States`).
- [ ] **Step 3: Implement** in `model.go`. Replace each exported `var` with an unexported slice plus a function. The comment stays at most 2 lines:

```go
var channels = []Channel{ChannelEmail, ChannelSMS}

// Channels returns a copy of every channel, in the order the admin API reports them.
func Channels() []Channel { return slices.Clone(channels) }

func (c Channel) Valid() bool { return slices.Contains(channels, c) }
```

`states`/`States()` follow the same pattern, with the same 8-state order. Then update every call site to the call form: `probe.go:69`, `query_admin.go:511`, `:514`, `:573`, `main_test.go:389` (`range model.Channels()` / `range model.States()`), and `providers.go:33` (`Channels: model.Channels(),`, so the fake entry gets its own array).
- [ ] **Step 4: Verify.** `cd api && gofmt -l . && GOTOOLCHAIN=auto go vet ./... && GOTOOLCHAIN=auto go test ./internal/model/ ./internal/config/ ./internal/store/ ./internal/admin/ ./cmd/... -count=1`. Expected: `gofmt` prints nothing and every package is `ok`. The unchanged `TestProviderTypes` (`[email sms]`) and the store Facets/Overview tests prove that order is unchanged. Then `grep -rnE 'model\.(Channels|States)\b[^(]' --include=*.go .` prints nothing.
- [ ] **Step 5: Commit** the six files with the message `refactor(api): model.Channels()/States() return copies; fake provider entry stops aliasing` plus the trailers.

---

### Task 3: F3 refuse an empty provider instance id

**Files:**
- Modify: `api/cmd/commsgun-api/main.go:214-218` (`buildProviders`)
- Modify: `api/cmd/commsgun-api/main_test.go` (line 489 fixture; new test at the end)

**Interfaces:**
- Produces: `buildProviders` returns the error `providers.<channel>: empty provider instance id` when `pc.ID == ""`. The check runs after the `LookupProviderType` check, so an unknown type still reports `providers.<channel>: unknown provider "<name>"`.

- [ ] **Step 1: Write the failing test** at the end of `main_test.go`:

```go
func TestBuildProvidersRefusesEmptyInstanceID(t *testing.T) {
	cfg := &config.Config{Providers: map[model.Channel]*config.ProviderCfg{
		model.ChannelEmail: {Name: "fake", PerMinute: 1, PerDay: 1},
	}}
	if _, _, err := buildProviders(cfg, nil); err == nil || err.Error() != `providers.email: empty provider instance id` {
		t.Fatalf("err %v", err)
	}
}
```

In `TestBuildProvidersUnknownType`, add `cfg.Providers[model.ChannelEmail].ID = "resend"` directly after `cfg.Providers[model.ChannelEmail].Name = "resend"`. This is a fixture addition only, and the pinned `unknown provider "smtp"` assertion is untouched.
- [ ] **Step 2: Run it and watch it fail.** `cd api && GOTOOLCHAIN=auto go test ./cmd/commsgun-api/ -run TestBuildProviders -count=1`. Expected: `main_test.go:<line>: err <nil>`, then FAIL, for `TestBuildProvidersRefusesEmptyInstanceID` only.
- [ ] **Step 3: Implement.** In `buildProviders`, directly after the `if !ok { … unknown provider … }` block, add `if pc.ID == "" { return nil, nil, fmt.Errorf("providers.%s: empty provider instance id", ch) }`.
- [ ] **Step 4: Verify.** `cd api && gofmt -l . && GOTOOLCHAIN=auto go test ./cmd/commsgun-api/ -count=1 -race`. Expected: `gofmt` prints nothing, then `ok  github.com/davcs86/commsgun/api/cmd/commsgun-api`. The pinned `TestBuildProvidersUnknownType` and `TestRefusesToStartOnBadConfig` pass unedited in their expected text.
- [ ] **Step 5: Commit** `main.go main_test.go` with the message `fix(api): buildProviders refuses an empty provider instance id` plus the trailers.

---

### Task 4: F1 an instance id that differs from the type name

**Files:**
- Create: `api/cmd/commsgun-api/instance_test.go`

**Interfaces:**
- Consumes (unchanged APIs): `buildProviders(cfg, wrap)` (`main.go`), `envFor`, `rcptA`, `subject` and `textBody` (`main_test.go`), `worker.New`, `worker.NewPoller`, `(*Worker).Tick`, `(*Poller).Tick`, `worker.InstanceKey`, `enqueue.Submit`, `store.Open`, `(*Store).Overview`, `(*Store).Backlog`, `provider.Fake` (`Script`, `SetStatus`), and `clock.NewFake`/`Set`. Task 1's local `id` is used by reversion R4.

The test passes on the code as it stands, because it guards behaviour #19 already has. Its red evidence is Step 3: every single-site reversion of id→name must fail it with that site's label. The test runs in this order: build the instance with `per_minute: 1`; enqueue one message on `primary` and one held message; run an interrupted tick (shutdown path); run a throttled tick (pause path); advance 11 min and send; advance to 12 min, check Backlog, then tick again so the released held message is sent through `primary`; advance to 13 min and poll; then enqueue two more and tick while the first send advances the clock by `MaxSendWindow`, so the second is expired at claim and its reservation released (R14). The R14 step was added in fix round 1; the committed `instance_test.go` is authoritative over the listing below, which predates it.

- [ ] **Step 1: Create the test file:**

```go
package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/config"
	"github.com/davcs86/commsgun/api/internal/enqueue"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/internal/worker"
)

// armedFake cancels the tick's context on its next send, as a shutdown mid-send would.
type armedFake struct {
	*provider.Fake
	cancel context.CancelFunc
}

func (a *armedFake) Send(ctx context.Context, m model.Message, b provider.Body) provider.SendResult {
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
		return provider.SendResult{Outcome: provider.Retryable, ErrorType: model.ErrTimeout}
	}
	return a.Fake.Send(ctx, m, b)
}

// An instance id unlike its type name must reach every key; config.Load still derives ID = Name.
func TestInstanceIDDiffersFromTypeName(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	cfg, err := config.Load(envFor(dir, nil))
	if err != nil {
		t.Fatal(err)
	}
	cfg.Providers[model.ChannelEmail] = &config.ProviderCfg{ID: "primary", Name: "fake", PerMinute: 1, PerDay: 100}
	app := cfg.Apps["app1"]
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "commsgun.db")+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	col := func(q string, args ...any) []string {
		t.Helper()
		rows, err := db.Query(q, args...)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var v string
			if err := rows.Scan(&v); err != nil {
				t.Fatal(err)
			}
			out = append(out, v)
		}
		return out
	}
	counted := func() string {
		t.Helper()
		return fmt.Sprint(col(`SELECT COALESCE(SUM(count),0) FROM rate_counters WHERE scope='provider:email:primary'`))
	}
	t0 := time.Date(2026, 12, 9, 12, 0, 30, 0, time.UTC)
	clk := clock.NewFake(t0)
	var logs bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logs, nil))

	armed := &armedFake{}
	providers, checkers, err := buildProviders(cfg, func(p provider.Provider) provider.Provider {
		armed.Fake = p.(*provider.Fake)
		return armed
	})
	if err != nil {
		t.Fatal(err)
	}
	key := worker.InstanceKey{Channel: model.ChannelEmail, ID: "primary"}
	if len(providers) != 1 || providers[key] == nil || len(checkers) != 1 || checkers[key] == nil {
		t.Fatalf("buildProviders key (main.go): providers %v checkers %v, want only %v",
			slices.Collect(maps.Keys(providers)), slices.Collect(maps.Keys(checkers)), key)
	}
	w, err := worker.New(st, providers, cfg, clk, log, func() float64 { return 0.5 })
	if err != nil {
		t.Fatalf("worker map check (worker.go newWorker): %v", err)
	}

	body := []byte(`{"channel":"email","to":["` + rcptA + `"],"subject":"` + subject + `","text":"` + textBody + `"}`)
	if _, f := enqueue.Submit(ctx, cfg, st, clk.Now(), &app, "k1", body, "127.0.0.1"); f != nil {
		t.Fatalf("submit: %+v", f)
	}
	if got := fmt.Sprint(col(`SELECT provider FROM messages`)); got != "[primary]" {
		t.Fatalf("enqueue (submit.go messages.provider): %s, want [primary]", got)
	}
	out, f := enqueue.Submit(ctx, &config.Config{}, st, clk.Now(), &app, "k2", body, "127.0.0.1")
	if f != nil {
		t.Fatalf("held submit: %+v", f)
	}
	heldID := out.Result.MessageIDs[0]

	tctx, cancel := context.WithCancel(ctx)
	armed.cancel = cancel
	if err := w.Tick(tctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("dispatch (worker.go dispatch id): Tick = %v, want the interrupted send's context.Canceled", err)
	}
	if got := fmt.Sprint(col(`SELECT COALESCE(provider,'NULL') FROM messages ORDER BY 1`)); got != "[primary primary]" {
		t.Fatalf("held release (worker.go Tick ReleaseHeld): messages.provider %s, want [primary primary]", got)
	}
	if got := fmt.Sprint(col(`SELECT DISTINCT scope FROM rate_counters WHERE scope LIKE 'provider:%'`)); got != "[provider:email:primary]" {
		t.Fatalf("dispatch (worker.go dispatch id): rate_counters.scope %s, want [provider:email:primary]", got)
	}
	if got := counted(); got != "[0]" {
		t.Fatalf("shutdown release (worker.go send): provider:email:primary counts %s, want [0]", got)
	}

	armed.Script(provider.SendResult{Outcome: provider.Throttled, PauseFor: 10 * time.Minute, PauseReason: provider.PauseRateLimit})
	if err := w.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(col(`SELECT provider FROM provider_pauses`)); got != "[provider:email:primary]" {
		t.Fatalf("pause (worker.go send PauseProvider): provider_pauses.provider %s, want [provider:email:primary]", got)
	}
	if got := counted(); got != "[0]" {
		t.Fatalf("throttle release (worker.go send ProviderRelease): provider:email:primary counts %s, want [0]", got)
	}
	var logged []string
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var rec struct{ Msg, Provider string }
		if json.Unmarshal([]byte(line), &rec) == nil && rec.Msg == "provider throttled" {
			logged = append(logged, rec.Provider)
		}
	}
	if fmt.Sprint(logged) != "[primary]" {
		t.Fatalf("throttle log (worker.go send provider attr): %v, want [primary]", logged)
	}
	ov, err := st.Overview(ctx, clk.Now(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if ps := ov.Providers[0]; ps.Channel != "email" || ps.PausedUntil == nil {
		t.Fatalf("Overview pause (query_admin.go Overview provider_pauses): %s paused_until %v, want email paused", ps.Channel, ps.PausedUntil)
	}
	if _, ok, err := st.Backlog(ctx, clk.Now(), cfg.Providers); err != nil || ok {
		t.Fatalf("Backlog scope (query.go Backlog providerScope): ok=%v err=%v while paused, want false", ok, err)
	}

	clk.Set(t0.Add(11 * time.Minute))
	if err := w.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	sent := col(`SELECT id FROM messages WHERE state=?`, model.StateSent)
	if len(sent) != 1 {
		t.Fatalf("send after pause: sent %v, want one", sent)
	}
	if ov, err = st.Overview(ctx, clk.Now(), cfg); err != nil {
		t.Fatal(err)
	}
	if used := ov.Providers[0].Minute.Used; used != 1 {
		t.Fatalf("Overview usage (query_admin.go Overview rate_counters): minute used %d, want 1", used)
	}

	clk.Set(t0.Add(12 * time.Minute))
	if oldest, ok, err := st.Backlog(ctx, clk.Now(), cfg.Providers); err != nil || !ok || !oldest.Equal(t0) {
		t.Fatalf("Backlog due (query.go Backlog messages.provider): oldest=%v ok=%v err=%v, want %v true", oldest, ok, err, t0)
	}
	if err := w.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(col(`SELECT provider||':'||state FROM messages WHERE id=?`, heldID)); got != "[primary:sent]" || len(armed.Sent()) != 2 {
		t.Fatalf("held message dispatch (worker.go Tick): %s after %d sends, want [primary:sent] after 2", got, len(armed.Sent()))
	}

	id := sent[0]
	armed.SetStatus("fake-"+id, provider.Delivered)
	clk.Set(t0.Add(13 * time.Minute))
	if err := worker.NewPoller(st, checkers, clk, log).Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(col(`SELECT state FROM messages WHERE id=?`, id)); got != "[delivered]" {
		t.Fatalf("poller checker key (main.go buildProviders checkers): state %s, want [delivered]", got)
	}
}
```

- [ ] **Step 2: Run it and commit.** Run `cd api && gofmt -l . && GOTOOLCHAIN=auto go vet ./cmd/... && GOTOOLCHAIN=auto go test ./cmd/commsgun-api/ -run TestInstanceIDDiffersFromTypeName -count=1 -race -v`. Expected: `gofmt` prints nothing, then `--- PASS: TestInstanceIDDiffersFromTypeName` and `ok`. Then commit the file with the message `test(api): an instance id unlike its type name reaches every key` plus the trailers. The commit comes first so that Step 3 can restore files with `git checkout`.
- [ ] **Step 3: Record every reversion.** For each row, apply exactly the one replacement (every row's old text, R7's two-line anchor included, occurs exactly once in its file; checked on the scratch copy), then run `cd api && GOTOOLCHAIN=auto go test ./cmd/commsgun-api/ -run TestInstanceIDDiffersFromTypeName -count=1`, check for FAIL with the row's text (after `instance_test.go:<line>: `), and restore with `git checkout -- <file>`. Paths are relative to `api/`, and line numbers are at d3a7c33.

| # | Site (file:line) | Replace | With | Expected failure text |
|---|---|---|---|---|
| R1 | `internal/enqueue/submit.go:106` (`messages.provider` at enqueue) | `in.Provider = p.ID` | `in.Provider = p.Name` | `enqueue (submit.go messages.provider): [fake], want [primary]` |
| R2 | `cmd/commsgun-api/main.go:222` (worker map + checker keys) | `k := worker.InstanceKey{Channel: ch, ID: pc.ID}` | `k := worker.InstanceKey{Channel: ch, ID: pc.Name}` | `buildProviders key (main.go): providers [{email fake}] checkers [{email fake}], want only {email primary}` |
| R3 | `internal/worker/worker.go:65` (worker map check) | `case pc.ID != k.ID:` | `case pc.Name != k.ID:` | `worker map check (worker.go newWorker): worker: channel email instance "primary" does not match configured "primary"` |
| R4 | `internal/worker/worker.go:153` (dispatch: HasDue, ProviderReserve, release, ClaimDue) | `ch, id := k.Channel, k.ID` | `ch, id := k.Channel, p.Name()` | `dispatch (worker.go dispatch id): Tick = <nil>, want the interrupted send's context.Canceled` |
| R5 | `internal/worker/worker.go:123` (ReleaseHeld writes `messages.provider`) | `w.st.ReleaseHeld(ctx, k.Channel, k.ID)` | `w.st.ReleaseHeld(ctx, k.Channel, w.providers[k].Name())` | `held release (worker.go Tick ReleaseHeld): messages.provider [fake primary], want [primary primary]` |
| R6 | `internal/worker/worker.go:203` (shutdown release, `rate_counters.scope`) | `errors.Join(ctx.Err(), w.st.ProviderRelease(bg, reservedAt, k.Channel, k.ID)` | `errors.Join(ctx.Err(), w.st.ProviderRelease(bg, reservedAt, k.Channel, p.Name())` | `shutdown release (worker.go send): provider:email:primary counts [2], want [0]` |
| R7 | `internal/worker/worker.go:212` (throttle release, `rate_counters.scope`) | the two lines `w.st.ProviderRelease(bg, reservedAt, k.Channel, k.ID),` + newline + three tabs + `w.st.PauseProvider(` (lines 212–213; the first line alone is also a substring of R6's line 203) | `w.st.ProviderRelease(bg, reservedAt, k.Channel, p.Name()),` + newline + three tabs + `w.st.PauseProvider(` | `throttle release (worker.go send ProviderRelease): provider:email:primary counts [2], want [0]` |
| R8 | `internal/worker/worker.go:213` (`provider_pauses.provider`) | `w.st.PauseProvider(bg, k.Channel, k.ID, until` | `w.st.PauseProvider(bg, k.Channel, p.Name(), until` | `pause (worker.go send PauseProvider): provider_pauses.provider [provider:email:fake], want [provider:email:primary]` |
| R9 | `internal/worker/worker.go:216` (throttle log attribute) | `"provider", k.ID,` | `"provider", p.Name(),` | `throttle log (worker.go send provider attr): [fake], want [primary]` |
| R10 | `internal/store/query_admin.go:585` (Overview usage scope) | `providerScope(ch, instance), w.kind` | `providerScope(ch, name), w.kind` | `Overview usage (query_admin.go Overview rate_counters): minute used 0, want 1` |
| R11 | `internal/store/query_admin.go:600` (Overview pause scope) | `providerScope(ch, instance), now.UnixMilli()` | `providerScope(ch, name), now.UnixMilli()` | `Overview pause (query_admin.go Overview provider_pauses): email paused_until <nil>, want email paused` |
| R12 | `internal/store/query.go:33` (Backlog scope: pause + counters) | `scope := providerScope(ch, p.ID)` | `scope := providerScope(ch, p.Name)` | `Backlog scope (query.go Backlog providerScope): ok=true err=<nil> while paused, want false` |
| R13 | `internal/store/query.go:62` (Backlog due `provider=?`) | `model.StateQueued, nowMS, ch, p.ID).Scan(&due)` | `model.StateQueued, nowMS, ch, p.Name).Scan(&due)` | `Backlog due (query.go Backlog messages.provider): oldest=0001-01-01 00:00:00 +0000 UTC ok=false err=<nil>, want 2026-12-09 12:00:30 +0000 UTC true` |
| R14 | `internal/worker/worker.go:167` (dispatch `release` closure, `rate_counters.scope`) | `release := func() error { return w.st.ProviderRelease(context.WithoutCancel(ctx), now, ch, id) }` | `release := func() error { return w.st.ProviderRelease(context.WithoutCancel(ctx), now, ch, p.Name()) }` | `expire release (worker.go dispatch release): [expired], provider:email:primary counts [2] after the deadline, want [expired] [0]` |

These texts were observed on a scratch copy with Tasks 1–3 applied. If any row passes, or fails with a different label, stop: that site is unguarded or mislabelled.
- [ ] **Step 4: Confirm the tree is clean.** `git status --porcelain` prints nothing, and `git log -1 --format=%s` is the Step 2 commit. Nothing new is committed in this step. Paste the 14 observed failure lines into the final report.

---

### Task 5: Whole-branch verification and report

**Files:** none changed.

- [ ] **Step 1: Run the API pipeline (CLAUDE.md).** `cd api && gofmt -l . && GOTOOLCHAIN=auto go vet ./... && GOTOOLCHAIN=$(GOTOOLCHAIN=auto go env GOVERSION) go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./... && GOTOOLCHAIN=auto go test ./... -race -count=1`. Expected: `gofmt` prints nothing, `vet` and `staticcheck` print nothing, and all 12 test packages print `ok` (`constants` has no test files).
- [ ] **Step 2: Run the scope guards.** `git diff d3a7c33 --stat -- ui platform-tenant.yml scripts api/internal/store/schema.sql api/internal/store/migrations api/internal/config/config.go` prints nothing: no UI file changed, so the UI pipeline is skipped. `git diff d3a7c33 -- api | grep -E '^-.*(t\.Fatalf|Error\(\) !=|want )' | grep -v 'StatusTimeout = %v, want 15s'` prints nothing, which means no asserted text was removed apart from F4's literal.
- [ ] **Step 3: Build the images and run smoke.** Run this from the repo root. The images are built from scratch Dockerfile copies that trust the proxy CA in the build stage only:

```bash
S=/tmp/claude-0/s/572822288849/scratchpad/plan-cg/docker; mkdir -p "$S"
sed 's#^RUN go mod download#COPY --from=ccr ca-bundle.crt /ccr-ca.crt\nRUN SSL_CERT_FILE=/ccr-ca.crt go mod download#' api/Dockerfile > "$S/api.Dockerfile"
sed 's#^RUN corepack enable#COPY --from=ccr ca-bundle.crt /ccr-ca.crt\nENV NODE_EXTRA_CA_CERTS=/ccr-ca.crt\nRUN corepack enable#' ui/Dockerfile > "$S/ui.Dockerfile"
docker build -f "$S/api.Dockerfile" --build-context ccr=/root/.ccr -t commsgun-api:dev api
docker build -f "$S/ui.Dockerfile" --build-context ccr=/root/.ccr -t commsgun-ui:dev ui
scripts/smoke.sh commsgun-api:dev commsgun-ui:dev
```

Expected: both builds succeed, and every smoke line is `PASS …` ending with `smoke: ok`. If Docker or a base-image pull fails for environment reasons (for example a Docker Hub 429; retry once), record that in the report. CI's `images` job, which builds the committed Dockerfiles, stands in (spec Verification 3).
- [ ] **Step 4: Write the final report.** Include: the 4 commit SHAs; the Step 1 tails; the 14 reversion lines from Task 4; the smoke tail or why it was skipped; every ruling above; and the triage's DEFER list verbatim for the PR body (I2, I3, held messages bound to the first-sorted instance, admin `provider` vs Overview name divergence, empty 500 `request_id`, `causeClass` unexported as a possible Rule 4 audit for the owner, SMTP session keeps only the last cause). Release note: the API image content changed (`api/` sources); the UI image did not; the edge still needs the bump PR merged and a deploy, and no bump PR is to be opened by hand. Do not push.
