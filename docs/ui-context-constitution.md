# commsgun ui — Constitution

Derived by `/context-constitution` (context-forge) on 2026-11-15; last refreshed 2026-11-15 from branch
`claude/context-constitution-parity-zggeq3` at commit `6ca1c16` — the repo state this analysis reflects. This file
captures the **non-obvious** patterns of the SvelteKit dashboard that no doc states. It does not restate
`CLAUDE.md`, the spec or CI.

> Inherits all rules of the root constitution (`context-constitution.md`, `CG-*`). This file lists only what is
> specific to **ui/**. It lives under the root `docs/`, not `ui/docs/`, because `ui/Dockerfile`'s `COPY . .` would
> pull it into the image build context (owner decision 2026-11-15).

## Floor (`UI-*`) — never-do, non-overridable

| ID | Rule | Why | Evidence |
|---|---|---|---|
| **UI-01** | A route has no `Origin` check of its own, and none may run before the kit's: `originGuard` is the first handle of `ui/src/hooks.server.ts`, which the kit owns, and SvelteKit's own check covers form posts. The app's `slots/handle.ts` runs after it. | A foreign `Origin` is refused before anything reads a cookie: 403 for a form post, 400 for anything else. | `ui/src/hooks.server.ts#handle` ("sequence(originGuard(env.origin), …"), `ui/e2e/probe.spec.ts` ("POST /probe refuses another origin and a signed-out caller") |

## Rules (`UI-*`) — binding, easy-to-miss conventions

| ID | Rule | Why | Evidence | Example |
|---|---|---|---|---|
| **UI-02** | Every admin API call goes through `createApi(getEnv(), fetch, locals.session?.token)`, built per request with SvelteKit's `fetch`; only the routes without a session (the import in `init`, the SSO callback) omit the token. A new endpoint is added to the `Endpoint` union. Never call global `fetch(API_BASE_URL…)`. | The wrapper owns the bearer token, the `Commsgun-Session` header (12.7), `AbortSignal.timeout(API_TIMEOUT_MS)`, the never-log-a-body `logFailure` shape, and `MESSAGE_ID` validation. The unit tests inject the fetch. | `ui/src/lib/server/api.ts#createApi`, `#logFailure`; `ui/src/routes/+page.server.ts#load`, `ui/src/routes/messages/+page.server.ts#load`, `ui/src/routes/messages/[id]/+page.server.ts#load`, `ui/src/routes/probe/+server.ts#GET`, `ui/src/hooks.server.ts#handle` (×5) | `ui/src/routes/messages/+page.server.ts#load` |
| **UI-03** | API failures are returned as data (`ApiResult` `{ok:false, reason}`), and each page section renders its own `<ApiError>`, so one failed call never blanks the page. The only exception is `messages/[id]`, where `not_found` → `error(404)`. | `error(502)` or a throw replaces the whole page. e2e asserts partial failure. | `ui/src/routes/+page.svelte`, `ui/src/routes/messages/+page.svelte`, `ui/src/lib/components/FilterSheet.svelte`; `ui/e2e/overview.spec.ts` ("setScenario('normal', ['facets'])"); exception `ui/src/routes/messages/[id]/+page.server.ts#load` | `ui/src/routes/+page.svelte` |
| **UI-04** | Filters live only in the URL, and the clock is injected: `parseFilters(url.searchParams, new Date())`. `toApiParams` always sends absolute `from`/`to`, with text cut at 200 UTF-8 bytes. Never send `range=` to the API or read `Date.now()` in `filters.ts`. | The API takes absolute bounds only; injected time keeps the filter tests deterministic. | `ui/src/lib/filters.ts#parseFilters`, `#toApiParams`; `ui/src/routes/+page.server.ts#load` | `ui/src/lib/filters.ts#parseFilters` |
| **UI-05** | e2e auth is set, not logged in (spec 12.10). The session is opaque, so `beforeEach` sets `SESSION_COOKIE` to the stub's fixed `STUB_SESSION_TOKEN`, which the stub's `GET /admin/v1/session` accepts; only the login specs drive the form. Stub fixtures are `fake-`-prefixed and sized to `loadEnv`'s minimums (16/32/32) and the `SESSION_TOKEN` pattern. | Driving the login form burns the 5/min limiter. Shorter fixtures make the server refuse to start, and a token off the pattern is dropped by the hook. | `ui/e2e/overview.spec.ts`, `ui/e2e/messages.spec.ts`, `ui/e2e/probe.spec.ts` (×3); `ui/e2e/stub-api.ts#STUB_TOKEN`, `#STUB_SESSION_TOKEN` | `ui/e2e/probe.spec.ts` |
| **UI-06** | The e2e specs run against the real API with its fake provider, which `scripts/ui-e2e.sh` starts; its state is global, which forces `workers: 1`. A state it never reaches is a unit test with fakes (`ui/src/lib/testing/`), and a lost, held or refused request goes through `ui/e2e/edge.ts`. Never add `page.route` mocks or raise workers. The kit's own specs `auth` and `admin` do use `page.route`; they are generated and no example. | Shared state gets flaky, and a made-up answer keeps a test green on a broken contract. | `ui/playwright.config.ts` ("workers: 1"), `ui/e2e/edge.ts`, `ui/src/lib/testing/api.ts#fakeApi` | `ui/e2e/probe.spec.ts` (`throughEdge`) |
| **UI-07** | A probe is its channel and its destination, and has one idempotency key. While it is remembered, each try of it sends that key: after a lost answer, from a sheet that was opened again, and once its content was typed back. Other content is another probe with a new key, and so is whatever follows a probe that the API took. The open tab remembers one probe, from Send until its fate is known or another one is tried, also one that did not leave; a reload forgets it. A success that comes after the failure of a newer try is not told: the next Send of it says "Probe queued" and sends no second message. A form gets the probe for the person who sent it; after somebody else has signed in, a sheet over a page that has not loaded since can still show the address, and sending it is refused. The form's `submit` puts the probe's key over the one the kit's `once` gives each form, which an edit would not change. Without JavaScript the key stays in the form whatever is typed, so on `idempotency_conflict`, which means other content, the action sends once more with a new key. The action forwards `idempotency-key`, `x-forwarded-for: getClientAddress()` and the provider the person saw. An answer that may have been lost (the API's deadline, or a 5xx that is not the action's own) is `no_answer`; neither it nor a later failure of the same probe says that the probe was not sent. | A new key on a retry sends a duplicate, and the API refuses a used key with another body (`idempotency_conflict`); dropping XFF loses the person's address as the message's source. | `ui/src/routes/(app)/probe/last-probe.svelte.ts#lastProbe`, `#Probe`; `ui/src/routes/(app)/probe/+page.svelte#submit`, `#edited`; `ui/src/routes/(app)/probe/+page.server.ts#actions`; `ui/src/lib/server/commsgun.ts#probeRefusal`; `ui/src/lib/probe.ts#failedProbe`, `#probeFailure` | — |
| **UI-09** | A provider's API key goes one way. The form posts it and the action sends it on; no load, no `fail()` data and no log carries it, so a refused form comes back without it. An empty key on Edit means that the stored one stays. | The answer to a form post is a page, which a browser keeps in its history. | `ui/src/routes/(app)/providers/new/+page.server.ts#actions`, `ui/src/lib/providers.ts#providerValues`, `ui/src/routes/(app)/providers/page.test.ts` ("never returns the key") | `ui/src/routes/(app)/providers/new/+page.server.ts` |

## Norms (`UI-*`) — defaults & asymmetry guidance

| ID | Norm | Why | Evidence | Example |
|---|---|---|---|---|
| **UI-08** | Routes and components import through the Node subpath alias `#lib/*` with a `.js` extension, not `$lib/...`. Modules inside `src/lib/` import each other relatively. | One style across N≥10 route and component sites. `hooks.server.ts` and the extensionless relative imports in `src/lib/server/env.ts`/`session.ts` are outliers. | `ui/package.json` (`imports`), `ui/src/routes/+page.server.ts`, `ui/src/routes/probe/+server.ts` vs `ui/src/hooks.server.ts` (outlier) | `ui/src/routes/probe/+server.ts` |

## Gotchas & scars

- **Fix waves hardened the redirect and limiter.** Dot-segment open redirect in `safeNext` (`cf23b21`), a bounded
  login limiter and a strict signature (`4ef7102`), and preserved form edits and filters on failure (`4c9a504`). Keep
  `safeNext` and the limiter bounds when touching login. Evidence: those commits, `ui/src/routes/login/+page.server.ts`.

## Candidate rules (unverified)

| Candidate | Why suspected | What would confirm it |
|---|---|---|
| The login limiter is safe only while 9202 stays bound to 127.0.0.1 behind Caddy (in memory, keyed by XFF) | `ui/src/routes/login/+page.server.ts#limiter` | homelab-platform `roles/tenant/templates/compose.yml.j2#ports` (`127.0.0.1:<host_port>`), `inventories/prod/group_vars/all/tenants.yml#routes.ui` (`commsgun` entry, `host_port: 9202`) |

## Pointers

| What | Where |
|---|---|
| Server-only admin calls; what the dashboard changes; secrets server-only, constant-time, never in fixtures | root `CLAUDE.md` intro, Rules 4–5 |
| Check pipeline and `PW_CHROMIUM_PATH` | root `CLAUDE.md#Commands` |
| Cookie flags, 12 h TTL, key derivation, 5/min login limit, 30 s overview refresh, proxy env | spec §7.2–7.5 |
| `components/ui/**` is generated shadcn code (ESLint-ignored); runes forced; `expect.requireAssertions` | `ui/eslint.config.js`, `ui/vite.config.ts` |

---
_Forged by [context-forge](https://github.com/davcs86/agent-plugins). It captures the
non-obvious — nothing here is invented; re-run `/context-constitution` to refresh after the code changes._
