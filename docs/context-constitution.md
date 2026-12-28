# commsgun (root) — Constitution

Derived by `/context-constitution` (context-forge) on 2026-11-15; last refreshed 2026-11-15 from branch
`claude/context-constitution-parity-zggeq3` at commit `6ca1c16`. On 2026-12-28, after the move to the tenant kit, every
citation was resolved against commit `8022215` and the rules that the move had changed were reworded or retired; the
code was not searched for new rules.

This file captures the **non-obvious**: the seams between `api/` and `ui/`, and between this repo and the edge
(`davcs86/homelab-platform`, the owner's private config repo), that no doc states, plus the scars behind them. It does
**not** restate `CLAUDE.md`, the plans' "Frozen contracts" tables (K1–K6, U1–U4) or CI (see `## Pointers`). Module-specific
rules live in `api/docs/context-constitution.md` (`API-*`) and `docs/ui-context-constitution.md` (`UI-*`, kept out of
`ui/` so it never enters the UI image build context). What the tenant kit owns is in `.agents/tenantkit.md`, not here.

> **ID scheme (CF-N5).** `K*`/`U*` in `docs/superpowers/plans/` are frozen wire contracts. The codebase invariants
> below use the sibling namespace `CG-*` and cite `K*`/`U*` where they touch one. Retired, never reused: `CG-07` (image
> publication: `.github/workflows/ci.yml` is the kit's, and `go tool tenantkit check` refuses an edited copy).

## Floor (`CG-*`) — never-do, non-overridable

| ID | Rule | Why | Evidence |
|---|---|---|---|
| **CG-01** | Never change the admin contract in `api/` alone. `proto/commsgun/v1/commsgun.proto` is its one schema, but both sides map the generated types **by hand**: a new field is also mapped in `api/internal/service/` and in `ui/src/lib/server/commsgun.ts` into `ui/src/lib/types.ts`; a new state, error type, channel, pause reason or hold reason is added to the UI's own lists. All in one PR. | CI refuses a removed or renamed field and stale generated code. Nothing refuses a field or a value that one side does not map: the field stays unseen, and the value is shown as its raw code or not at all. The UI's unit tests run on fakes; only `pnpm test:e2e` and `scripts/contract-smoke.sh` run both sides. | `buf.yaml` ("FILE"), `.github/workflows/ci.yml` ("buf breaking against the base branch", "Generated code is fresh"); fields: `api/internal/service/admin.go#GetStats`, `#message`, `#GetMessage`, `#GetFacets`, `#GetOverview`, `#ListProbes`, `api/internal/service/providers.go#ListProviders` → `ui/src/lib/server/commsgun.ts#stats`, `#message`, `#attempt`, `#facets`, `#overview`, `#probeOptions`, `#providers`; values: `api/internal/model/model.go#State`, `#ErrorType`, `#Channel`, `api/internal/provider/provider.go#PauseAuth`, `api/internal/store/dispatch.go#windowPauseReason`, `api/internal/service/providers.go#pauseCredential`, `api/internal/store/enqueue.go#holdNoProv` → `ui/src/lib/types.ts#STATES`, `#ERROR_LABELS`, `#CHANNELS`, `ui/src/lib/components/ProviderUsage.svelte#PAUSE_REASONS`, `ui/src/lib/components/PauseAlert.svelte#REASONS`, `ui/src/lib/components/MessageAlert.svelte` ("no_provider") |

## Rules (`CG-*`) — binding, easy-to-miss conventions

| ID | Rule | Why | Evidence | Example |
|---|---|---|---|---|
| **CG-02** | Limits are mirrored across modules and with the edge with no single source. When one changes, change its twins: the provider settings' bounds (`ProviderSettings` in `proto/` ↔ the form's `RULES` and `parseSettings`), the probe's destination (`SendProbeRequest.to` 320 ↔ `PROBE_DESTINATION_MAX`), filter text (`AdminFilterMaxLen` 200 ↔ `TEXT_FILTER_MAX_BYTES`), range (`AdminMaxRange` 31 d ↔ `API_MAX_RANGE_MS` 31 d, which cuts an address, and `MAX_CUSTOM_RANGE_MS` 30 d, which the form refuses over), the sealing key's minimum (`MinSecretLen` 32 ↔ the manifest's `min_length` of `credentials_key`) and the enqueue body (`MaxBodyBytes` 262144 ↔ the manifest's `body_limit` of `enqueue`). The limits of passwords, sessions, sign-in, the internal token and the service keys are the kit's. | `CLAUDE.md` Rule 2 makes `constants.go` look like the only home. After a one-sided change the UI truncates or refuses differently from the API, or the edge passes a key the API refuses or cuts a body it would take. | `api/internal/constants/constants.go#MinSecretLen`, `#AdminFilterMaxLen`, `#AdminMaxRange`, `#MaxBodyBytes`; `proto/commsgun/v1/commsgun.proto#ProviderSettings`, `#SendProbeRequest`; `ui/src/lib/constants.ts#TEXT_FILTER_MAX_BYTES`, `#MAX_CUSTOM_RANGE_MS`, `#API_MAX_RANGE_MS`, `#PROBE_DESTINATION_MAX`; `ui/src/lib/providers.ts#parseSettings`, `#RULES`; `platform-tenant.yml#secrets.credentials_key`, `#routes.enqueue.body_limit` | — |
| **CG-03** | The UI reads the client's address from `X-Forwarded-For` and trusts one proxy (`ADDRESS_HEADER=x-forwarded-for`, `XFF_DEPTH=1`), set identically in the UI image and `scripts/ui-e2e.sh`. A new UI curl or test context sends `X-Forwarded-For`. | Without the header a request has no client address, which the sign-in limits count by. The origin no longer comes from the headers: the kit's `originGuard` answers 400 "Bad origin" to an `Origin` that is not `ORIGIN`. | `ui/Dockerfile` ("ADDRESS_HEADER=x-forwarded-for"), `scripts/ui-e2e.sh`, `scripts/contract-smoke.sh#ui_curl` | `ui/playwright.config.ts` |
| **CG-04** | `@sveltejs/adapter-node` and `@sveltejs/kit` are pinned **exactly**, because reading the client's address and refusing a form post from another origin are their behaviour, not the app's. Never caret them. A bump re-runs `ui/e2e/probe.spec.ts` and `scripts/contract-smoke.sh`, which check both. | Owner answer 2026-11-15: the pin is load-bearing. A changed address reading puts the wrong source on a probe and the wrong key in the sign-in limit. `go tool tenantkit check` accepts a caret. | `ui/package.json#devDependencies`; `ui/e2e/probe.spec.ts` ("POST /probe refuses another origin and a signed-out caller", "an email probe is queued once, from the browser address"), `scripts/contract-smoke.sh` ("probe from another origin is 403") | — |
| **CG-05** | The probe is a cross-module contract by **error name**. The UI reads a refusal's status, name and details: `sender_required`, the field `to`, `provider_mismatch`, `probe_app_missing` and any 403 (the form reloads its options), `idempotency_conflict` (sent once more with a new key), the quota `day` and the retry delay. The probe app id `ops` is a constant in `api/` and config on the edge. Renaming an error, giving it another Connect code, or changing `ops` on one side breaks the probe. | Of the names, e2e reaches only the two conflicts a page can cause. `sender_required`, `probe_app_missing` and `channel_not_allowed` are only in the UI's fakes, which stay green after a rename. | `api/internal/service/admin.go#probeApp`, `#SendProbe`, `#submitRefusal`, `api/internal/enqueue/validate.go` ("sender_required"), `api/internal/enqueue/handler.go` ("idempotency_conflict", "channel_not_allowed") → `ui/src/lib/server/commsgun.ts#probeRefusal`, `ui/src/lib/probe.ts#refusedProbe`, `ui/src/routes/(app)/probe/+page.server.ts#actions`; `ops` on the edge is in the values of `platform-tenant.yml#settings.config`, in the owner's private config repo | — |
| **CG-06** | Edge-coupled budgets. The smokes run the images at `platform-tenant.yml`'s `mem_limit` (API 96m, UI 192m), and `scripts/contract-smoke.sh` fails when a peak reaches it; an argon2id hash over the API's is an OOM kill that fails the sign-in (spec 12.1). Changing a ceiling is an owner decision (plan). The kit stops everything `serve` runs within 8 s, under the edge's `stop_grace_period: 30s`; `ShutdownTimeout` (6 s) stays under those 8 s, with time left to close what is still open. An SMTP session that is open then ends with the process: go-smtp closes none after its `Shutdown`. | The edge takes the manifest from the images' commit, so a raise here is a raise there, and it checks no upper bound. | `platform-tenant.yml#services.api.mem_limit`, `#services.api.stop_grace_period`, `#services.ui.mem_limit`; `scripts/contract-smoke.sh#memory`, `scripts/smoke.sh` ("OOM-killed"), `scripts/ui-smoke.sh`; `.agents/tenantkit.md` ("within one 8 s budget"), `api/internal/listeners/listeners.go#serveUntil`, `api/internal/constants/constants.go#ShutdownTimeout`, `api/internal/listeners/listeners_test.go#TestListenersStopWithinTheKitsBudget`; `README.md` ("this app's manifest for the edge") | — |
| **CG-08** | A new setting is added on every side together. A `COMMSGUN_CONFIG` key: `api/internal/config/config.go`, the manifest's `settings.config` schema and the edge's values. An API env var: the code and the manifest's `services.api.env`. A subscriber app: `settings.config` and `settings.service_keys`, there with class `smtp` when it has `smtp_submission` and class `app` otherwise. The UI's env vars are the kit's (`ui/src/env.ts`); commsgun adds none there. | `config.Load` uses `DisallowUnknownFields`, and the schema refuses unknown keys, so a key that one side does not know stops the start or the deploy; an app without its service key, or a service key without its app, stops the start. An env var that the manifest does not set never reaches the container. | `api/internal/config/config.go#Load`, `#rawApp`, `#CheckServiceClasses`; `platform-tenant.yml#settings.config`, `#settings.service_keys`, `#services.api.env`; `ui/src/env.ts` ("tenantkit: generated, do not edit") | — |
| **CG-10** | `CREDENTIALS_KEY` never changes on its own: the edge generates it once (`credentials_key`), and `init-secrets` fills it only where it is missing. The database's backups and this key belong together. | Every provider's API key is sealed with it. With another value each provider is unusable, and the channel's messages wait, until somebody enters the keys again. | `api/internal/seal/seal.go#New`, `api/internal/pool/pool.go#Usable`, `platform-tenant.yml#secrets.credentials_key` | — |

## Norms (`CG-*`) — defaults & asymmetry guidance

| ID | Norm | Why | Evidence | Example |
|---|---|---|---|---|
| **CG-09** | Smoke checks that need a shell target the UI image only. Inspect the API image from outside (`docker inspect`), never with `docker exec`. | The API image is distroless: it has no shell. | `api/Dockerfile` ("gcr.io/distroless/static-debian13"), `scripts/contract-smoke.sh` ("api user", "ui uid") | `scripts/contract-smoke.sh` ("api user") |

## Gotchas & scars

- **XFF is read from opposite ends, and that is only safe behind Caddy.** The API takes the *first*
  `X-Forwarded-For` entry (K6, `api/internal/enqueue/submit.go#SourceIP`), while the UI takes the *last*
  (`XFF_DEPTH=1`). On the probe hop the UI sends a single address, which the API reads the same way
  (`ui/src/routes/(app)/probe/+page.server.ts#actions`, `api/internal/service/admin.go#sourceIP`). On the
  enqueue route, Caddy (no `trusted_proxies`) overwrites any inbound XFF, so first-entry is not spoofable. Never add
  `trusted_proxies` to the `enqueue` route, and never expose 9200 without Caddy. Evidence: `platform-tenant.yml#routes.enqueue`, confirmed from both sides.
- **UI packages are all devDependencies on purpose.** adapter-node bundles devDependencies into the build and keeps
  `dependencies` external, and the image holds the build and no `node_modules`. `pnpm add <lib>` (into `dependencies`)
  builds, and then its import on the server fails in the container. Evidence: `ui/package.json` (no `dependencies`
  key), `ui/Dockerfile` ("COPY --from=build /src/build ./build").
- **The contract smoke greps UI copy and wire strings.** `No provider · 1 held`, `Probe queued.`,
  `data-testid="message"`, the `/messages/` link, the cookie `__Host-commsgun_session`, the probe's 403 for a foreign
  `Origin`, the 303 to `/login`, and 404 on 9200 for the admin and session RPCs are asserted by
  `scripts/contract-smoke.sh`, and so are `/healthz/api` not answering 200 before the API runs, and `admin create` and
  `admin disable` (CLI verb shape), the second ending that person's session. Rewording any of them fails the CI job
  `contract-smoke` (`.github/workflows/contract.yml`).

## Candidate rules (unverified)

| Candidate | Why suspected | What would confirm it |
|---|---|---|
| Dashboard probes are meant to spend app `ops`'s real quota (email 2/min, 5/day on the edge) | The probe enqueues as `ops` through `SubmitNamespaced` | The owner confirms, or a dedicated probe app |

## Pointers (already documented or CI-enforced — not restated here)

| What | Where |
|---|---|
| Ports, paths, env names, response codes, image names are frozen (K1–K7, U1–U4, as the move to the kit left them) | `CLAUDE.md#Rules` 1; `docs/superpowers/plans/*` "Frozen contracts"; `docs/test-map.md` ("Bases for replacements and drops") |
| API limits only in `constants.go`; 9200 tailnet-only, 9201 unpublished; no secret/body/address in logs; server-only constant-time secrets; digest and SHA pins | `CLAUDE.md#Rules` 2–6 |
| Design: lifecycle, retries, storage, admin API, probe | `docs/superpowers/specs/2026-11-13-commsgun-design.md`, `…-hello-world-probe-design.md` |
| CI gates: buf lint and breaking, fresh generated code, gofmt, vet, staticcheck, `go test -race`, `tenantkit check`, the manifest, `pnpm check`, e2e, shellcheck, revision-label assert, smokes, import, soak, rollback | `.github/workflows/ci.yml`, `.github/workflows/contract.yml` |
| Release and bump flow | `README.md#Release`, `CLAUDE.md#Release` |

---
_Forged by [context-forge](https://github.com/davcs86/agent-plugins). It captures the
non-obvious — nothing here is invented; re-run `/context-constitution` to refresh after the code changes._
