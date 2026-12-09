# Provider readiness and debt cleanup — design

> Status: approved for execution (the owner agreed the scope and opted out of further questions; rulings are
> marked) · 2026-12-09
> Source: `docs/repo-surveyor/debt-radar-findings.md` (survey at `b1cf467`).

## Intent

The owner wants a cleaner codebase, ready for the next feature. That feature is several email providers per
channel, each with its own rate limit set in configuration, with the worker balancing load across them.

This spec makes the code ready for that feature without building it (owner: "Completely agree"). Each
provider instance gets an identity of its own. One provider-type table replaces the two name switches. The
provider and channel debt is fixed, and so are the P2 debt items that need no edge decision.

**Success:**

1. The future multi-provider spec can add a second instance on a channel without touching the scope keys,
   the pause table, the checker map or the provider construction.
2. Every finding listed under Goals below is closed with a test.
3. No byte of the wire, the config or the stored data changes.

## Goals

1. **Provider instance identity.** Introduce an instance id distinct from the provider type name (`resend`,
   `fake`). Everything that today keys on the provider name uses the instance id instead:
   - `providerScope` (API-08)
   - `ClaimDue` / `HasDue` / `ReleaseHeld`
   - `PauseProvider`
   - `worker.CheckerKey`
   - the `messages.provider` value written at enqueue (`enqueue/submit.go:103-104`)
   - the worker's provider map

   Under today's config (one provider per channel), the instance id **equals today's provider name**. Every
   stored value is then byte-identical: scope strings `provider:<channel>:<name>`, `provider_pauses.provider`
   and `messages.provider`. A test asserts this.
2. **One provider-type table.** A single table of provider types replaces both `buildProviders`' switch
   (`api/cmd/commsgun-api/main.go:216-222`) and `config.buildProviders`' switch
   (`api/internal/config/config.go:297-306`). Each entry has:
   - the type name
   - the channels it serves
   - its required credential check (`RESEND_API_KEY`; `COMMSGUN_ALLOW_FAKE` for `fake`)
   - its constructor

   The error messages and their text stay as today. The tests pin them.
3. **Channel and state enumerations.** Add `model.Channels`, `model.States` and a `Valid()` method. They
   replace the hand-written checks:
   - `admin/handler.go:132`
   - `admin/probe.go:20,99`
   - `enqueue/validate.go:90`
   - `config/config.go:222,290`
   - `store/query_admin.go:511-513,571`
   - `admin/handler.go:147-149`
   - the dead `State.Final()` (`model/model.go:27`), which is removed or put to use
4. **Provider debt:**
   - `resend.go:198`: `Status` uses the same `+1` overflow check as `Send`.
   - `worker/poller.go:85`: the status poll gets its own constant, `StatusTimeout` in `constants.go`
     (Rule 2). Its value equals today's `SendTimeout`, so behaviour is unchanged.
   - `store/dispatch.go:133-136` and `:178-181`: the duplicated `provider_pauses` upsert becomes one helper.
   - `resend.go:146,158-166`: the classification that matches on Resend's error prose gets contract tests
     pinning today's fixtures. Matching on the prose itself stays, since Resend exposes no stable codes.
5. **The P2 debt items that need no edge decision:**
   - **Enqueue 500 cause** (`enqueue/submit.go:124-125`, `handler.go:120`). Log an enumerated cause class
     (for example the store sentinel or the Go error type name) with the request and message ids. Never log
     raw error text, which Rule 4 forbids and which the already-logged `admin.fail` defect shows is unsafe.
     The probe and SMTP paths get the same treatment.
   - **SMTP reply mapping** (`submission/message.go:49-52`). It uses exported code constants from `enqueue`,
     not string literals. A test fails if a code used by `ReplyFor` is not one `enqueue` can produce.
   - **UI cookie helpers.** One helper each for the session cookie set, the OIDC-transaction cookie set and
     the OIDC-transaction cookie delete, in `ui/src/lib/server/`. They replace:
     - `login/+page.server.ts:58-66`
     - `auth/callback/+page.server.ts:45-51,94-102`
     - `login/sso/+server.ts:29-35`
     - `account/+page.server.ts:92-98`
     - the deletes at `auth/callback:32,42,68` and `auth/link:29`

     The cookie attributes stay byte-identical.

## Non-goals

- **No multi-provider configuration, load balancing or send-time provider choice.** That is the next feature
  spec.
- **No change to the edge contract.** That covers the `COMMSGUN_CONFIG` schema, `platform-tenant.yml`, ports,
  env var names and the admin JSON (CG-01) (Rule 1).
- **No schema change or migration** (API-02).
- **The `source_ip` / `X-Forwarded-For` finding is out of scope.** It depends on what the edge strips, which
  is still to be confirmed (see the report's Needs confirmation).
- **The P3 findings not listed above are out of scope,** including the UI read-response validation and the
  admin 400-vs-422 split.

## Anti-goals

- **No new abstraction beyond what the goals name.** A provider-type table is fine. A plugin system is not.
- **Respect API-07.** Interfaces stay narrow and consumer-owned.
- **No change visible on the wire or in stored data.** The existing handler, store and e2e tests pass
  without edits to expected bodies, and smoke is unchanged.

## Constraints

- **CLAUDE.md Rules 1–7.** Rule 2 (constants only in `constants.go`), Rule 4 (no secret, body, subject or
  address in logs or errors) and Rule 7 (comments at most 2 lines) bind directly.
- **Every API-\* invariant in `api/docs/context-constitution.md`.** API-08 (scope strings) and API-07
  (narrow interfaces) are at stake. So are the CG seams in `docs/context-constitution.md` and the UI-\*
  invariants in `docs/ui-context-constitution.md`.
- **Both images change.** The edge needs the bump PR merged and a deploy (README Release).

## Approaches considered

| | Approach | Decision |
|---|---|---|
| Ready, not built | Instance identity, one provider-type table and the debt fixes; no contract change | **Chosen** (owner) |
| Build multi-provider now | Change the config schema, pick the provider at send time, balance load | Rejected for this spec: it changes the edge contract and how dispatch works, so it is its own spec |

## Left to the builder

- Where the provider-type table lives (`provider` or `config`), its field names, and the instance-id field
  name on `config.ProviderCfg`.
- The cause enumeration's exact shape for the enqueue 500, within Rule 4.
- The task order, as long as every step leaves both pipelines green.

## Verification

1. The API pipeline is green (`gofmt -l`, `go vet`, `staticcheck`, `go test -race`). The UI pipeline is
   green (`pnpm check`, `lint`, `test`, `test:e2e`).
2. A store or worker test asserts that the scope, pause and `messages.provider` values are byte-identical to
   today's under the current config shape.
3. `scripts/smoke.sh commsgun-api:dev commsgun-ui:dev` passes if Docker is available. If it is not, the PR
   says so and CI's `images` job stands in for it.
