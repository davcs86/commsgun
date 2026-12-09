# Provider readiness and debt cleanup Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give each provider instance an identity, replace the two provider-name switches with one provider-type table, and close the provider, channel and P2 debt findings, with no byte of wire, config or stored data changed.

**Architecture:** `config.ProviderCfg` gains an instance `ID` (equal to the type name under today's one-provider-per-channel config). The worker, poller and `main` key providers by `worker.InstanceKey{Channel, ID}`; the store, enqueue and admin overview derive scopes and `messages.provider` from `ID`. A provider-type table in `config` serves both validation and construction. The rest are local fixes, each with its own test.

**Tech Stack:** Go 1.27 (`api/`, modernc sqlite, `log/slog`), SvelteKit 3 + Vitest (`ui/`).

**Spec:** `docs/superpowers/specs/2026-12-09-provider-readiness-cleanup-design.md`

## Global Constraints

- "No byte of the wire, the config or the stored data changes." Scope strings stay `provider:<channel>:<name>`; `provider_pauses.provider` and `messages.provider` stay byte-identical.
- "No change to the edge contract": no change to the `COMMSGUN_CONFIG` schema, `platform-tenant.yml`, ports, env var names or the admin JSON (CG-01).
- "No schema change or migration" (API-02): never touch `api/internal/store/schema.sql` or `migrations/`.
- "The existing handler, store and e2e tests pass without edits to expected bodies, and smoke is unchanged." Adding the new `ID` field to hand-built `config.ProviderCfg` fixtures is allowed; changing an asserted body, status or error text is not.
- "The error messages and their text stay as today."
- "No new abstraction beyond what the goals name. A provider-type table is fine. A plugin system is not." API-07: interfaces stay narrow and consumer-owned; never mock `*store.Store`.
- CLAUDE.md Rule 2: new durations only in `api/internal/constants/constants.go`. Rule 4: no secret, body, subject, address or raw error text in a log or error string. Rule 7: comments state constraints only, at most 2 lines.
- UI-08: routes import `#lib/server/cookies.js`; modules inside `src/lib/` import each other relatively.
- Commit only on the current branch; every commit message ends with the session's two trailer lines (Co-Authored-By, Claude-Session).

## Review Focus

1. **The same provider type on two channels** (`fake` on email and sms, as `main_test` and the e2e config use): both instances have ID `fake`, so any map keyed by ID alone collides. Expected: both channels dispatch and poll independently. Pinned by `TestSameTypeOnTwoChannels` (Task 3) and the updated `TestBuildProvidersOneCheckerPerChannel` (Task 3).
2. **Rows written before the upgrade** (`messages.provider='resend'`, `provider_pauses.provider='provider:email:resend'`, `rate_counters.scope='provider:email:resend'`): the new code must claim, count and honour them unchanged. Pinned by `TestInstanceScopesByteIdentical` (Task 3).
3. **A store error whose text holds an address** reaching a 500 on enqueue, probe or SMTP: the new cause log must carry a class, never the text. Pinned by the three "without text" tests (Task 6).
4. **An oversized 2xx status body whose first `ProviderResponseMaxBytes` bytes are valid JSON**: today it parses; after the fix it must be refused like `Send`. Pinned by `TestResendStatusBodyIsCapped` (Task 4).
5. **Resend error prose in other casings and quote styles**: the prose match must keep today's result. Pinned by `TestResendProseClassificationContract` (Task 4).

## Rulings (builder's choices the spec leaves open)

- The provider-type table lives in `config` (`api/internal/config/providers.go`), because its credential checks read `Config` fields; `config` may import `provider` (no cycle).
- The instance-id field is `config.ProviderCfg.ID`; `Name` keeps meaning the type name. The admin JSON (`ProviderStatus.name`, probe `provider`) keeps reading `Name`.
- `worker.CheckerKey` is renamed `worker.InstanceKey{Channel, ID}` and keys both the worker's provider map and the poller's checker map. ID alone is not unique (Review Focus 1).
- `State.Final()` has no caller and is removed with its test.
- The session `maxAge > 0` guard stays at the call sites: each returns a different failure shape.
- The enqueue 500 cause is `context_canceled`, `context_deadline_exceeded`, or the Go type (`%T`) of the innermost wrapped error. A failed enqueue has no request or message id yet; `request_id` is logged as known (empty).

---

### Task 1: Channel and state enumerations

**Files:**
- Modify: `api/internal/model/model.go` (add enumerations, `Valid()`, remove `State.Final`)
- Modify: `api/internal/model/model_test.go` (replace the `Final` test)
- Modify: `api/internal/admin/handler.go:132-150` (drop `knownState`)
- Modify: `api/internal/admin/probe.go:20,99`
- Modify: `api/internal/enqueue/validate.go:90`
- Modify: `api/internal/config/config.go:222,290`
- Modify: `api/internal/store/query_admin.go:511-513,571`

**Interfaces:**
- Produces: `model.Channels []model.Channel` = `{ChannelEmail, ChannelSMS}` in that order; `model.States []model.State` = `{StateQueued, StateSending, StateSent, StateDelivered, StateBounced, StateComplained, StateFailed, StateExpired}` in that order; `func (c model.Channel) Valid() bool`; `func (s model.State) Valid() bool`.

- [ ] **Step 1: Write the failing test** in `model_test.go` (delete the `Final` test):

```go
func TestEnumerations(t *testing.T) {
	if got := fmt.Sprint(Channels); got != "[email sms]" { t.Fatalf("Channels %s", got) }
	if got := fmt.Sprint(States); got != "[queued sending sent delivered bounced complained failed expired]" { t.Fatalf("States %s", got) }
	for _, c := range Channels { if !c.Valid() { t.Errorf("%s invalid", c) } }
	for _, s := range States { if !s.Valid() { t.Errorf("%s invalid", s) } }
	for _, c := range []Channel{"", "Email", "push"} { if c.Valid() { t.Errorf("%q valid", c) } }
	for _, s := range []State{"", "Queued", "held"} { if s.Valid() { t.Errorf("%q valid", s) } }
}
```

- [ ] **Step 2: Run it to see it fail:** `cd api && go test ./internal/model/` → FAIL (undefined: Channels).
- [ ] **Step 3: Implement** the enumerations and `Valid()` (`slices.Contains` over the slice), delete `State.Final`. Replace each hand-written check with `Valid()` / the slice: `admin/handler.go` channel and state checks (delete `knownState`), `probe.go` (`probeChannels = model.Channels`, `!ch.Valid()`), `validate.go:90`, `config.go:222,290`, `query_admin.go` `Facets` (build the two string slices from `model.Channels`/`model.States`) and `Overview`'s loop (`range model.Channels`).
- [ ] **Step 4: Run the API pipeline:** `cd api && gofmt -l . && go vet ./... && GOTOOLCHAIN=$(go env GOVERSION) go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./... && go test ./... -race` → `gofmt` prints nothing, all `ok`. `grep -rn 'ChannelEmail && \|ChannelEmail, model.ChannelSMS\|knownState\|Final()' api --include=*.go | grep -v _test` prints nothing.
- [ ] **Step 5: Commit** `refactor(api): model.Channels, model.States and Valid() replace hand-written checks`.

---

### Task 2: One provider-type table

**Files:**
- Create: `api/internal/config/providers.go`
- Modify: `api/internal/config/config.go:19-25,286-317` (`buildProviders` uses the table; keep the method name)
- Modify: `api/cmd/commsgun-api/main.go:209-233` (`buildProviders` uses the table)
- Test: `api/internal/config/config_test.go`, `api/cmd/commsgun-api/main_test.go`

**Interfaces:**
- Produces:
  ```go
  type ProviderType struct {
  	Name     string
  	Channels []model.Channel
  	Check    func(c *Config, path string) error // path is e.g. "COMMSGUN_CONFIG providers.email"
  	New      func(c *Config, hc *http.Client) provider.Provider
  }
  func LookupProviderType(name string) (ProviderType, bool)
  ```
  Entries: `resend` (channels `{ChannelEmail}`, check `RESEND_API_KEY` non-empty, `New` = `provider.NewResend(c.ResendAPIKey, hc, "")`) and `fake` (channels `model.Channels`, check `c.AllowFake`, `New` = `provider.NewFake()`).

- [ ] **Step 1: Write the failing tests.** In `config_test.go`, `TestProviderErrorTextPinned`: load a valid config, mutate as named, assert `err.Error()` equals exactly:
  - email name `smtp` → `COMMSGUN_CONFIG providers.email.name: unknown provider for this channel`
  - sms name `resend` → `COMMSGUN_CONFIG providers.sms.name: unknown provider for this channel`
  - email `resend`, no `RESEND_API_KEY` → `RESEND_API_KEY: required when COMMSGUN_CONFIG providers.email.name is "resend"`
  - email `fake`, no `COMMSGUN_ALLOW_FAKE` → `COMMSGUN_ALLOW_FAKE: must be 1 when COMMSGUN_CONFIG providers.email.name is "fake"`
  - unknown channel key `push` → `COMMSGUN_CONFIG providers.push: unknown channel`

  Also `TestProviderTypes`: `LookupProviderType("resend")` has channels `[email]`, `"fake"` has `[email sms]`, `"smtp"` is not found.
  In `main_test.go`, `TestBuildProvidersUnknownType`: a hand-built config with email name `smtp` → error text exactly `providers.email: unknown provider "smtp"`; and a config with email `resend` builds a `*provider.Resend`.
- [ ] **Step 2: Run them:** `cd api && go test ./internal/config/ ./cmd/commsgun-api/` → FAIL (undefined: LookupProviderType). The text cases may already pass; they pin today's text.
- [ ] **Step 3: Implement** the table, then make `config.buildProviders` do: lookup; if not found or the channel is not in `Channels` → the unknown-provider error; else `Check`. Make `main.buildProviders` construct via `t.New(cfg, hc)`, keeping its unknown-type error text. Delete both switches and the `providerResend`/`providerFake` constants if unused.
- [ ] **Step 4: Run the API pipeline** (Task 1 Step 4 command) → all green.
- [ ] **Step 5: Commit** `refactor(api): one provider-type table for validation and construction`.

---

### Task 3: Provider instance identity

**Files:**
- Modify: `api/internal/config/config.go` (`ProviderCfg.ID`, set in `buildProviders`)
- Modify: `api/internal/worker/worker.go`, `api/internal/worker/poller.go` (`InstanceKey`, maps)
- Modify: `api/cmd/commsgun-api/main.go` (`buildProviders` return types)
- Modify: `api/internal/store/dispatch.go`, `query.go` (`Backlog`), `query_admin.go` (`Overview`): scope and `messages.provider` from the instance id
- Modify: `api/internal/enqueue/submit.go:103-104`
- Test: `api/internal/worker/worker_test.go`, `poller_test.go`, `api/cmd/commsgun-api/main_test.go`; add `ID:` to every hand-built `config.ProviderCfg` in tests (15 literals across `main_test`, `admin`, `enqueue/helpers_test`, `store/query_admin_test`, `store/sweep_test`, `submission`, `worker`)

**Interfaces:**
- Consumes: `config.LookupProviderType` (Task 2).
- Produces:
  - `config.ProviderCfg{ID, Name string; PerMinute, PerDay int}`; `ID` is the instance id, set to `rp.Name` by `config.buildProviders`.
  - `worker.InstanceKey struct{ Channel model.Channel; ID string }` (replaces `CheckerKey`).
  - `worker.New(st *store.Store, providers map[InstanceKey]provider.Provider, cfg *config.Config, clk clock.Clock, log *slog.Logger, rnd func() float64) (*Worker, error)`; `newWorker` likewise. It fails when a provider is nil, its channel has no config entry, the entry's `ID` differs from the key's `ID`, or the entry's `Name` differs from `p.Name()`.
  - `worker.NewPoller(st *store.Store, checkers map[InstanceKey]provider.StatusChecker, ...)`; it looks up `InstanceKey{m.Channel, *m.Provider}`.
  - `main.buildProviders(cfg, wrap) (map[worker.InstanceKey]provider.Provider, map[worker.InstanceKey]provider.StatusChecker, error)`.
  - Store methods `HasDue`, `ClaimDue`, `ProviderReserve`, `ProviderRelease`, `PauseProvider`, `ReleaseHeld` and `providerScope` keep their types; rename the `provider string` parameter to `instance` (and in `dispatchStore`).

- [ ] **Step 1: Write the failing tests** in the worker package:
  - `TestInstanceScopesByteIdentical` (Verification §2): build `cfg` with `config.Load` from a real-shaped `COMMSGUN_CONFIG` (one app `app1` with email, `providers.email.name = "resend"`), `RESEND_API_KEY` and a 32-char `ADMIN_API_TOKEN`; assert `cfg.Providers[email].ID == "resend"`. Enqueue one email through `enqueue.Submit`. Build the worker with `{InstanceKey{email, "resend"}: provider.NewResend("k", srv.Client(), srv.URL)}` against an `httptest` server answering 429 `rate_limit_exceeded`; tick. Assert exactly: `SELECT provider FROM messages` = `resend`; `SELECT DISTINCT scope FROM rate_counters WHERE scope LIKE 'provider:%'` = only `provider:email:resend`; `SELECT provider FROM provider_pauses` = `provider:email:resend`.
  - `TestSameTypeOnTwoChannels`: config `fake` on email and sms; worker map `{InstanceKey{email,"fake"}: f1, InstanceKey{sms,"fake"}: f2}`; one email and one sms message queued; one tick sends each through its own instance (`f1.Sent()` has the email, `f2.Sent()` the sms).
  - `TestNewRejectsInstanceIDMismatch`: key `InstanceKey{email, "other"}` with config ID `fake` → `New` errors.
  - Update `TestBuildProvidersOneCheckerPerChannel` (main_test, `fake` on both channels) to assert two providers and two checkers keyed `InstanceKey{ch, "fake"}`, each checker that channel's provider.
- [ ] **Step 2: Run them:** `cd api && go test ./internal/worker/ ./cmd/commsgun-api/` → FAIL (undefined: InstanceKey).
- [ ] **Step 3: Implement.** Worker: iterate keys sorted by `(Channel, ID)`; take limits from `cfg.Providers[k.Channel]`; pass `k.ID` to every store call and to `ReleaseHeld`; the throttle log's `provider` attribute carries `k.ID`. `enqueue.SubmitWindowed` writes `in.Provider = p.ID`. `store.Backlog` and `Overview` use `p.ID` for `providerScope` and the `provider=?` filter; `Overview`'s JSON `name` stays `p.Name`. `admin/probe.go#providerName` stays `p.Name`. Update test fixtures (`ID:` on each hand-built `ProviderCfg`; worker/poller test maps to `InstanceKey`) without changing any asserted body.
- [ ] **Step 4: Run the API pipeline** → all green. Also `grep -rn 'CheckerKey' api` prints nothing.
- [ ] **Step 5: Commit** `refactor(api): provider instance identity keys scopes, pauses, checkers and messages.provider`.

---

### Task 4: Resend status overflow and prose contract

**Files:**
- Modify: `api/internal/provider/resend.go:198`
- Test: `api/internal/provider/resend_test.go`

- [ ] **Step 1: Write the tests.**
  - `TestResendStatusBodyIsCapped`: a 200 whose body is `{"last_event":"delivered"}` padded with spaces to `ProviderResponseMaxBytes+1` bytes → `Status` returns `Pending` and a non-nil error. The same body padded to exactly `ProviderResponseMaxBytes` → `Delivered`, nil.
  - `TestResendProseClassificationContract` (characterization; must pass against today's `classify`), via `Send` with `errBody`:

    | status | name | message | outcome | error type |
    |---|---|---|---|---|
    | 403 | `validation_error` | `The example.org domain is not verified. Please, add and verify your domain on https://resend.com/domains` | Permanent | `sender_not_verified` |
    | 403 | `validation_error` | `THE EXAMPLE.ORG DOMAIN IS NOT VERIFIED.` | Permanent | `sender_not_verified` |
    | 403 | `validation_error` | `You can only send testing emails to your own email address` | Permanent | `unknown` |
    | 403 | `forbidden` | `The example.org domain is not verified.` | Permanent | `unknown` |
    | 422 | `validation_error` | ``Invalid `to` field. The email address needs to follow the `email@example.com` format.`` | Permanent | `invalid_recipient` |
    | 422 | `validation_error` | `Invalid 'to' field` | Permanent | `invalid_recipient` |
    | 422 | `validation_error` | `"to" must be a valid email` | Permanent | `invalid_recipient` |
    | 400 | `validation_error` | `The TO FIELD is required` | Permanent | `invalid_recipient` |
    | 422 | `validation_error` | ``Invalid `from` field.`` | Permanent | `provider_rejected` |
    | 400 | `missing_required_field` | ``Missing `subject` field.`` | Permanent | `provider_rejected` |

- [ ] **Step 2: Run:** `cd api && go test ./internal/provider/ -run 'StatusBodyIsCapped|ProseClassification'` → the cap test FAILS (today the padded body parses); the contract test PASSES (if a row fails, today's behaviour differs from the table: fix the row to today's result, never `classify`).
- [ ] **Step 3: Implement** in `Status`: read `ProviderResponseMaxBytes+1`, and `raw = nil` when longer than the cap, as `Send` does.
- [ ] **Step 4: Run the API pipeline** → all green.
- [ ] **Step 5: Commit** `fix(api): resend Status refuses an oversized body; pin the prose classification`.

---

### Task 5: Status-poll timeout and one pause upsert

**Files:**
- Modify: `api/internal/constants/constants.go` (add `StatusTimeout = 15 * time.Second` beside `SendTimeout`)
- Modify: `api/internal/worker/poller.go:85`
- Modify: `api/internal/store/dispatch.go:133-136,177-183`
- Test: `api/internal/worker/poller_test.go`, `api/internal/store/dispatch_test.go`

**Interfaces:**
- Produces: `constants.StatusTimeout`; in `store`, `func upsertPause(ctx context.Context, ex execer, scope string, until time.Time, reason string) error` with `type execer interface{ ExecContext(context.Context, string, ...any) (sql.Result, error) }` (satisfied by `*sql.Tx` and `*sql.DB`); it stores `until.UnixMilli()`.

- [ ] **Step 1: Write the failing tests.**
  - `TestPollUsesStatusTimeout` (poller_test): `constants.StatusTimeout == 15*time.Second`; a checker that records `ctx.Deadline()` sees a deadline within `(StatusTimeout-time.Second, StatusTimeout]` of `time.Now()` taken just before the poll.
  - `TestPauseUpsertOverwrites` (dispatch_test): `PauseProvider(email, "fake", t1, "auth")` then `PauseProvider(email, "fake", t2, "rate_limit")` → one `provider_pauses` row, `until = t2` in ms, `reason = rate_limit`. Then with the pause expired and the minute window full, `ProviderReserve` overwrites the same row with reason `window_minute`.
- [ ] **Step 2: Run:** `cd api && go test ./internal/worker/ ./internal/store/` → FAIL (undefined: constants.StatusTimeout); the upsert test may already pass (it pins behaviour).
- [ ] **Step 3: Implement**: the constant (comment ≤ 2 lines), the poller using it, and both upserts calling `upsertPause` (the tx in `ProviderReserve`, `s.w` in `PauseProvider`, which still `translate`s).
- [ ] **Step 4: Run the API pipeline** → all green.
- [ ] **Step 5: Commit** `refactor(api): StatusTimeout for polls; one provider_pauses upsert`.

---

### Task 6: Enqueue 500 cause on enqueue, probe and SMTP

**Files:**
- Modify: `api/internal/enqueue/submit.go` (`Failure.Cause`, `causeClass`, `storeFailure`)
- Modify: `api/internal/enqueue/handler.go:119-121`
- Modify: `api/internal/admin/probe.go` (`probeSend` returns the cause; `probes` logs it)
- Modify: `api/internal/submission/server.go` (session keeps the cause; `Logout` logs it)
- Test: `api/internal/enqueue/submit_test.go`, `handler_test.go`, `api/internal/admin/probe_test.go`, `api/internal/submission/server_test.go`

**Interfaces:**
- Produces: `enqueue.Failure.Cause string` (set only on the 500 branch of `storeFailure`); `func causeClass(err error) string` returning `context_canceled`, `context_deadline_exceeded` (via `errors.Is`), else `fmt.Sprintf("%T", innermost)` where `innermost` follows `errors.Unwrap` to the end.
- Log shapes: enqueue `Error "enqueue store failure"` with `cause`, `request_id`; probe `Error "probe store failure"` with `cause`, `request_id`; SMTP `smtp session` line gains `cause` only when a submit failed with one.

- [ ] **Step 1: Write the failing tests.**
  - `TestCauseClass` (submit_test): `fmt.Errorf("a: %w", context.Canceled)` → `context_canceled`; `context.DeadlineExceeded` → `context_deadline_exceeded`; `fmt.Errorf("a: %w", &addrErr{"bob@example.com"})` (a test type) → `*enqueue.addrErr`; `errors.New("bob@example.com")` → `*errors.errorString`.
  - `TestStoreFailureLogsCauseWithoutText` (handler_test): the fake store's `Enqueue` returns `errors.New("disk full for bob@example.com")`; the response is still exactly 500 `{"error":"internal"}`; the log holds `"cause":"*errors.errorString"` and contains neither `bob@` nor `disk full`.
  - `TestProbeStoreFailureLogsCauseWithoutText` (probe_test): same failing store through `POST /admin/v1/probes`; same assertions on the admin log.
  - `TestSMTPStoreFailureLogsCauseWithoutText` (server_test): an `Enqueuer` whose `Enqueue` fails the same way; DATA gets `451 4.3.0`; the `smtp session` line holds `"cause":"*errors.errorString"`, no `bob@`, no `disk full`.
- [ ] **Step 2: Run:** `cd api && go test ./internal/enqueue/ ./internal/admin/ ./internal/submission/` → FAIL.
- [ ] **Step 3: Implement** as in Interfaces. No raw error text anywhere (Rule 4).
- [ ] **Step 4: Run the API pipeline** → all green.
- [ ] **Step 5: Commit** `feat(api): log an enumerated cause for enqueue, probe and SMTP 500s`.

---

### Task 7: SMTP reply mapping uses enqueue's codes

**Files:**
- Modify: `api/internal/enqueue/handler.go:30-31`, `api/internal/enqueue/validate.go:172-213` (exported constants replace the literals)
- Modify: `api/internal/submission/message.go:44-60`
- Test: `api/internal/submission/message_test.go`

**Interfaces:**
- Produces in `enqueue`: `CodeChannelNotAllowed = "channel_not_allowed"`, `CodeIdempotencyConflict = "idempotency_conflict"`, `CodeSenderNotAllowed = "sender_not_allowed"`, `CodeInvalidSubject = "invalid_subject"`, `CodeBodyRequired = "body_required"`, `CodeInvalidReplyTo = "invalid_reply_to"` (replacing `errNotAllowed`, `errIdemConflict` and the validate.go literals). In `submission`: `var notAllowedCodes = []string{CodeChannelNotAllowed, CodeSenderNotAllowed}` and `var contentCodes = []string{CodeInvalidSubject, CodeBodyRequired, CodeInvalidReplyTo, CodeIdempotencyConflict}`; `ReplyFor` matches with `slices.Contains`.

- [ ] **Step 1: Write the failing test** `TestReplyForCodesAreProducedByEnqueue`: for every code in `notAllowedCodes` and `contentCodes`, look up a producer in a `map[string]func(t) *enqueue.Failure`; a missing producer is `t.Fatalf`. Each producer drives `enqueue.SubmitWindowed` on the `realStore` helper with an input of the implementer's choice (two submits with one key and different bodies for `idempotency_conflict`) and the test asserts `f.Code == code` and `ReplyFor(f)` is `replyNotAllowed` or `replyContent` by list.
- [ ] **Step 2: Run:** `cd api && go test ./internal/submission/` → FAIL (undefined: enqueue.CodeChannelNotAllowed / notAllowedCodes).
- [ ] **Step 3: Implement** the constants and the lists; `TestReplyFor` stays unedited.
- [ ] **Step 4: Run the API pipeline** → all green. `grep -n '"channel_not_allowed"\|"sender_not_allowed"\|"invalid_subject"\|"body_required"\|"invalid_reply_to"\|"idempotency_conflict"' api/internal/submission/message.go api/internal/enqueue/validate.go` prints nothing.
- [ ] **Step 5: Commit** `refactor(api): SMTP replies map enqueue's exported codes`.

---

### Task 8: UI cookie helpers

**Files:**
- Create: `ui/src/lib/server/cookies.ts`, `ui/src/lib/server/cookies.test.ts`
- Modify: `ui/src/routes/login/+page.server.ts:60-66`, `ui/src/routes/auth/callback/+page.server.ts:32,42,45-51,68,96-102`, `ui/src/routes/login/sso/+server.ts:29-35`, `ui/src/routes/account/+page.server.ts:92-98`, `ui/src/routes/auth/link/+server.ts:29`

**Interfaces:**
- Produces:
  ```ts
  export function setSessionCookie(cookies: Cookies, token: string, maxAge: number): void;
  export function setOidcCookie(cookies: Cookies, value: string, maxAge: number): void;
  export function deleteOidcCookie(cookies: Cookies): void;
  ```
  Attributes, byte-identical to today: session `{ path: '/', httpOnly: true, secure: true, sameSite: 'strict', maxAge }`; OIDC `{ path: '/auth', httpOnly: true, secure: true, sameSite: 'lax', maxAge }`; OIDC delete `{ path: '/auth' }`.

- [ ] **Step 1: Write the failing test** `cookies.test.ts`: a recording fake `Cookies`; `setSessionCookie(c, 'tok', 60)` → one `set` call `toStrictEqual([SESSION_COOKIE, 'tok', {path:'/', httpOnly:true, secure:true, sameSite:'strict', maxAge:60}])`; `setOidcCookie(c, 'sealed', 600)` → `[OIDC_COOKIE, 'sealed', {path:'/auth', httpOnly:true, secure:true, sameSite:'lax', maxAge:600}]`; `deleteOidcCookie(c)` → one `delete` call `[OIDC_COOKIE, {path:'/auth'}]`.
- [ ] **Step 2: Run:** `cd ui && pnpm test -- src/lib/server/cookies.test.ts` → FAIL (module not found).
- [ ] **Step 3: Implement** the helpers and replace every listed site (routes import `#lib/server/cookies.js`); `maxAge` guards stay at the call sites. The `SESSION_COOKIE` deletes in `hooks.server.ts`, `logout` and `account:65` are out of scope.
- [ ] **Step 4: Run the UI pipeline:** `cd ui && pnpm install --frozen-lockfile && pnpm check && pnpm lint && pnpm test && PW_CHROMIUM_PATH=<chromium if playwright's own is absent> pnpm test:e2e --trace off` → all pass. `grep -rn "sameSite" ui/src/routes` prints nothing.
- [ ] **Step 5: Commit** `refactor(ui): one helper each for the session and OIDC-transaction cookies`.

---

### Final verification (after all tasks)

- API pipeline (Task 1 Step 4) → green.
- UI pipeline (Task 8 Step 4) → green.
- `docker build -t commsgun-api:dev api && docker build -t commsgun-ui:dev ui && scripts/smoke.sh commsgun-api:dev commsgun-ui:dev` → every check passes; if Docker is unavailable, say so (CI's `images` job stands in).
- `git diff 7304448 --stat -- platform-tenant.yml api/internal/store/schema.sql api/internal/store/migrations ui/src/lib/types.ts ui/e2e/stub-api.ts` prints nothing.
- Release note: both images change (`api/` and `ui/` sources); the edge still needs the bump PR merged and a deploy.
