# commsgun api — Constitution

Derived by `/context-constitution` (context-forge) on 2026-11-15; last refreshed 2026-11-15 from branch
`claude/context-constitution-parity-zggeq3` at commit `6ca1c16`. On 2026-12-28, after the move to the tenant kit, every
citation was resolved against commit `8022215` and the rules that the move had changed were reworded or retired; the
code was not searched for new rules.

This file captures the **non-obvious** patterns of the Go module that no doc states. It does not restate `CLAUDE.md` or CI.

> Inherits all rules of the root constitution (`../../docs/context-constitution.md`, `CG-*`). This file lists only
> what is specific to **api/**.

## Floor (`API-*`) — never-do, non-overridable

| ID | Rule | Why | Evidence |
|---|---|---|---|
| **API-01** | Every terminal transition (`sent`, `failed`, `expired`) clears the bodies **in the same UPDATE** by appending the `clearBodies` const. A new path to a terminal state that writes only `state` is a defect. | Subjects can hold one-time codes. Bodies left behind stay on disk for 30 days, which breaks spec §6.4 and owner decision 14. Only tests enforce this. | `api/internal/store/dispatch.go#clearBodies`, used in `#RecordAttempt`, `#failTx`, `#ExpireDue`, `#ExpireClaimed` (×4) |
| **API-02** | Never edit a merged migration. A schema change is a new numbered file `api/internal/store/migrations/NNNN_<name>.sql`, one above the last. `api/internal/store/schema.sql` and `api/internal/store/legacy/` are the schema before the kit, which only tests and `api/tools/record-goldens` open: they stay as they are. | The kit applies each file above the stored version, forward only and without a checksum: an edited file never reaches an existing `/data` volume, and nothing says so. A gap, a duplicate number, or a stored version newer than the image's makes the process refuse to start (spec 12.1: no rollback past a migration). | `api/internal/store/migrations/migrations.go#Run`, `api/internal/store/migrations/0001_commsgun.sql`, `api/internal/store/migrations/0002_providers.sql`; `.agents/skills/add-migration/SKILL.md` ("A merged migration is never edited"); `api/internal/store/store.go#initSchema` (the old schema) |

## Rules (`API-*`) — binding, easy-to-miss conventions

| ID | Rule | Why | Evidence | Example |
|---|---|---|---|---|
| **API-03** | Writes go only to the single writer `s.w` (the kit's one connection, `BEGIN IMMEDIATE`), in the shape `BeginTx` → deferred rollback → `translate` on every error returned. Reads go to the read-only pool `s.r`. | Without `translate`, a lock or full-disk error is not `ErrBusy`: the enqueue API answers 500 instead of 503 with `Retry-After`, and the admin API an opaque internal error instead of `unavailable` with a delay. Writing through `s.r` fails at runtime (read-only). | `api/internal/store/kit.go#New`, `api/internal/store/store.go#translate`; `api/internal/store/enqueue.go#Enqueue`, `dispatch.go#ClaimDue`, `#ProviderReserve`, `#RecordAttempt`, `poll.go#advancePoll` (×5); consumers `api/internal/enqueue/submit.go#storeFailure`, `api/internal/service/admin.go#fail` | `api/internal/store/enqueue.go#Enqueue` |
| **API-04** | State transitions are guarded: `UPDATE … WHERE id=? AND state=?` plus `affectedOne`/`affectedSent`, returning `ErrNotSending`/`ErrNotSent`. Never write an unguarded `WHERE id=?`. | An unguarded update races the lease or the sweep and can resurrect a finished message. The poller treats `ErrNotSent` as benign. | `api/internal/store/dispatch.go#Unclaim`, `#ExpireClaimed`, `poll.go#RecordPoll`, `#ClearPoll` (×4 + in-txn checks); `api/internal/worker/poller.go#poll` | `api/internal/store/dispatch.go#Unclaim` |
| **API-05** | Store methods never read a clock. They take `now time.Time` and persist `now.UTC().UnixMilli()`. commsgun's clock and randomness are chosen once, in the service's `Open` (`clock.Real{}`, `rand.Float64`), where tests replace them through `Options`. `NewMailgun` sets `time.Now` itself: an outlier, no example. The kit's wiring in `api/cmd/commsgun-api/main.go` has its own. | `time.Now()` in store or worker code makes tests nondeterministic and breaks the stats bucket arithmetic. | `api/internal/clock/clock.go` (package doc), `api/internal/service/runtime.go#Open`, `#Options`; `api/internal/store/enqueue.go#Enqueue`, `sweep.go#Sweep`, `poll.go#DuePolls`; `api/internal/worker/worker.go#Backoff`; outlier `api/internal/provider/mailgun.go#NewMailgun` | `api/internal/store/sweep.go#Sweep` |
| **API-06** | Any write that follows a provider call uses `context.WithoutCancel(ctx)`. | After SIGTERM, an accepted send would otherwise go unrecorded, or a rate reservation would never be released. | `api/internal/worker/worker.go#send` ("bg := context.WithoutCancel"), `#dispatch` (release, `ExpireClaimed`), `api/internal/worker/poller.go#poll` (×3) | `api/internal/worker/worker.go#send` |
| **API-07** | Consumers depend on narrow interfaces they define themselves, and tests use hand-written fakes. A constructor takes that interface; `worker.New` and `worker.NewPoller` take the concrete `*store.Store` and store it as one. Never widen the dependency or mock `*store.Store`. | Fits the existing fakes; a wide interface forces every fake to grow. | `api/internal/enqueue/handler.go#Enqueuer`, `api/internal/worker/worker.go#dispatchStore`, `#instances`, `api/internal/worker/poller.go#pollStore`, `#checkers`, `api/internal/health/health.go#Pinger`, `api/internal/pool/pool.go#rows` (×7); `api/internal/enqueue/helpers_test.go#fakeStore` | `api/internal/worker/worker.go#dispatchStore` |
| **API-08** | Rate-counter and pause keys are composite **scope strings**: `app:<app>:<channel>` and `provider:<channel>:<id>`, where `<id>` is the provider's id: `<type>-<8 hex>`, or the type's name for the imported one. `provider_pauses.provider` stores the scope, not the id. Windows come only from `enqueue.go#windowsAt` (UTC minute / UTC day); a month is the sum of its day counters, so the sweep keeps a provider's day counters for longer than a month. | `WHERE provider='resend'` silently matches nothing, and a shorter sweep would give a provider its month's quota back. | `api/internal/store/enqueue.go#Enqueue` ("app:%s:%s"), `api/internal/store/dispatch.go#providerScope`, `#ProviderReserve`, `#PauseProvider`, `api/internal/store/sweep.go#Sweep`, `api/internal/store/query_admin.go#Overview` | `api/internal/store/dispatch.go#providerScope` |
| **API-09** | A write path other than HTTP enqueue goes through `SubmitNamespaced` or `SubmitWindowed` (keys stored as `<ns>/<key>`), never `Submit`. Namespaces in use: `probe`, `smtp`. | `/` is outside `keyPattern`, so namespaced keys cannot collide with the real `ops` client's idempotency keys. | `api/internal/enqueue/submit.go#SubmitNamespaced`, `#SubmitWindowed`, `#namespaceSep`; `api/internal/service/admin.go#SendProbe`, `#probeNamespace`; `api/internal/submission/message.go#Namespace`, `api/internal/submission/server.go` ("SubmitWindowed") | `api/internal/service/admin.go#SendProbe` |
| **API-10** | The Resend `Idempotency-Key` is the message id, and the send window is bounded by `SendDeadline` (24 h − `IdempotencySafetyMargin`). Never raise `MaxSendWindow` or the margin past Resend's 24 h memory, and never change the key. | Past 24 h, a retry sends the message twice. | `api/internal/provider/resend.go#Send`, `api/internal/store/dispatch.go#SendDeadline`, `api/internal/worker/worker.go#dispatch`, `dispatch.go#ExpireDue` | — |
| **API-12** | A claim pins its message to its provider (`pinned_until`, `PinWindow`) before the send. Only an answer that says the message was not accepted removes the pin; a new `provider.SendResult` that cannot say so sets `Unsure`. | Another provider would send a message that the first one may have accepted: only the same provider can recognise the repeat. | `api/internal/store/dispatch.go#ClaimDue`, `#RecordAttempt` (`keepPin`), `#Unclaim`; `api/internal/provider/provider.go#SendResult`, `api/internal/worker/worker.go#send` | `api/internal/provider/mailgun.go#Send` |
| **API-13** | A provider's `Permanent` answer is about that provider, except `invalid_recipient`: the message goes to an enabled provider that has not refused it, and fails when there is none, also once the last one it waited for is disabled or deleted (`FailRefused`, each tick). An adapter answers `invalid_recipient` only when the address itself is wrong. | A wrong `invalid_recipient` fails a message that the next provider would have delivered. | `api/internal/store/dispatch.go#RecordAttempt`, `#anotherProvider`, `#FailRefused` | `api/internal/provider/mailgun.go#classify` |
| **API-14** | A provider row is never deleted, and its credential only leaves `pool` inside a client. Delete erases the credential and sets `deleted_at`; `Providers`, `EnabledProviders` and `FindProvider` leave deleted rows out; only the labels of past messages read them. `updated_at` is the row's revision: reserving a slot and pausing for an answer pass the one they read, and do nothing once it moved on. | A reused id would inherit the old one's counters, pauses and messages, and the import would add the first provider again. A change saved during a tick would otherwise be undone by the old limits or key. | `api/internal/store/providers.go#DeleteProvider`, `#changeProvider`, `#ImportProvider`, `api/internal/store/dispatch.go#changedSince`, `api/internal/pool/pool.go#Seal`, `#client` | `api/internal/store/providers.go#Providers` |

## Norms (`API-*`) — defaults & asymmetry guidance

| ID | Norm | Why | Evidence | Example |
|---|---|---|---|---|
| **API-11** | Error responses never carry request data. The enqueue port answers `{"error":"<snake_code>"[,"field"\|"window"]}`: reuse `enqueue.WriteFailure`. An admin RPC refuses with the kit's `rpc.Refuse`: a Connect code, a stable snake_case name as the message, and the field, quota or retry delay as details; a store error goes through `fail`, and what is unexpected is answered as `internal error` and logged by class (`store.CauseClass`), never with the error's text. | Subscribers and the UI match on the names (CG-05), and a cause may name a table or a file, or quote a stored value. | `api/internal/enqueue/submit.go#WriteFailure`, `api/internal/listeners/listeners.go#NotFound`; `api/internal/service/admin.go#fail`, `#filter`, `#submitRefusal`, `api/internal/service/service.go#internal`, `api/internal/store/cause.go#CauseClass` | `api/internal/service/admin.go#fail` |

## Gotchas & scars

- **Provider error names pass `safeErrorName` before they are stored or logged.** `attempts.provider_error` is shown
  by the admin API and UI; a new path that keeps a provider string uses the same gate. Evidence:
  `api/internal/provider/resend.go#safeErrorName`, `#Send`, `#Status`. Mailgun has no names, only text, which passes
  `safeMessage` into `attempts.message`.
- **`sweep never deletes unfinished messages`** (commit `e608662`) and **an idempotent repeat returns the original
  result** (commit `8122f81`) are scars from the final-review fix waves. Keep both behaviours when touching
  `sweep.go` or `Enqueue`.

## Candidate rules (unverified)

| Candidate | Why suspected | What would confirm it |
|---|---|---|
| `outcomeName` mapping `Throttled` → `permanent` is unreachable and would mislabel logs if the early return in `send` moved | `api/internal/worker/worker.go#outcomeName` | A test removing the early return |

## Pointers

| What | Where |
|---|---|
| Limits only in `constants.go`; logs carry ids only; constant-time secrets | root `CLAUDE.md#Rules` 2, 4, 5 |
| Lifecycle, retries, storage, admin API | `docs/superpowers/specs/2026-11-13-commsgun-design.md` §6 |
| `fake` provider requires `COMMSGUN_ALLOW_FAKE=1` | `README.md` Configuration, `api/internal/config/config.go#buildProviders` |

---
_Forged by [context-forge](https://github.com/davcs86/agent-plugins). It captures the
non-obvious — nothing here is invented; re-run `/context-constitution` to refresh after the code changes._
