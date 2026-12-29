# commsgun ui — Constitution

Derived by `/context-constitution` (context-forge) on 2026-11-15; last refreshed 2026-11-15 from branch
`claude/context-constitution-parity-zggeq3` at commit `6ca1c16`. On 2026-12-28, after the move to the tenant kit, every
citation was resolved against commit `8022215` and the rules that the move had changed were reworded or retired; the
code was not searched for new rules.

This file captures the **non-obvious** patterns of the SvelteKit dashboard that no doc states. It does not restate `CLAUDE.md`,
the spec or CI.

> Inherits all rules of the root constitution (`context-constitution.md`, `CG-*`). This file lists only what is
> specific to **ui/**. It lives under the root `docs/`, not `ui/docs/`, because `ui/Dockerfile`'s `COPY . .` would
> pull it into the image build context (owner decision 2026-11-15). Retired, never reused: `UI-05` (the stub's session:
> the specs sign in through the kit's `signIn` in `ui/e2e/env.ts`).

## Floor (`UI-*`) — never-do, non-overridable

| ID | Rule | Why | Evidence |
|---|---|---|---|
| **UI-01** | A route has no `Origin` check of its own, and none may run before the kit's: `originGuard` is the first handle of `ui/src/hooks.server.ts`, which the kit owns, and SvelteKit's own check covers form posts. The app's `slots/handle.ts` runs after it. | A foreign `Origin` is refused before anything reads a cookie: 403 for a form post, 400 for anything else. | `ui/src/hooks.server.ts#handle` ("sequence(originGuard(env.origin), …"), `ui/e2e/probe.spec.ts` ("POST /probe refuses another origin and a signed-out caller") |

## Rules (`UI-*`) — binding, easy-to-miss conventions

| ID | Rule | Why | Evidence | Example |
|---|---|---|---|---|
| **UI-02** | Every API call goes through `commsgun(event)`, the kit's client as the signed-in person. A load passes the call and its mapper to `section`. What a failure logs is the fixed line of `logFailure`: the RPC and a status, never the request or the API's message. | The kit's client owns the internal token, the session header and the timeout. A refusal's text may hold an address, which no log carries (`CLAUDE.md` Rule 4). | `ui/src/lib/server/commsgun.ts#commsgun`, `#section`, `#logFailure`; `ui/src/lib/server/commsgun.test.ts` ("section failure log"); `ui/src/routes/(app)/+page.server.ts#load`, `ui/src/routes/(app)/messages/+page.server.ts#load`, `ui/src/routes/(app)/messages/[id]/+page.server.ts#load`, `ui/src/routes/(app)/probe/+page.server.ts#load`, `ui/src/routes/(app)/providers/+page.server.ts#load` (×5) | `ui/src/routes/(app)/messages/+page.server.ts#load` |
| **UI-03** | API failures are returned as data (`Section` `{ok:false, reason}`), and each page section renders its own `<ApiError>`, so one failed call never blanks the page. A load throws only where nothing is left to show: a message that does not exist (404), and the provider forms, which need the provider types. | A throw replaces the whole page. Partial failure is tested with fakes, not in e2e. | `ui/src/lib/server/commsgun.ts#section`, `ui/src/lib/types.ts#Section`, `ui/src/lib/components/ApiError.svelte`; `ui/src/routes/(app)/+page.svelte`, `ui/src/routes/(app)/messages/+page.svelte`; `ui/src/routes/(app)/page.test.ts` ("with only stats down, the provider usage and facets still load"); exceptions `ui/src/routes/(app)/messages/[id]/+page.server.ts#load`, `ui/src/routes/(app)/providers/new/+page.server.ts#known`, `ui/src/routes/(app)/providers/[channel]/[id]/edit/+page.server.ts#named` | `ui/src/routes/(app)/+page.svelte` |
| **UI-04** | Filters live only in the URL, and the clock is injected: `parseFilters(url.searchParams, now)`, which cuts text at 200 UTF-8 bytes. `toMessageFilter` always sends absolute `from`/`to`. Never send a named range to the API or read the clock in `filters.ts`. | The API takes absolute bounds only; injected time keeps the filter tests deterministic. | `ui/src/lib/filters.ts#parseFilters`, `ui/src/lib/server/filter.ts#toMessageFilter`; `ui/src/routes/(app)/+page.server.ts#load` | `ui/src/lib/filters.ts#parseFilters` |
| **UI-06** | The e2e specs run against the real API with its fake provider, which `scripts/ui-e2e.sh` starts; its state is global, which forces `workers: 1`. A state it never reaches is a unit test with fakes (`ui/src/lib/testing/`), and a lost, held or refused request goes through `ui/e2e/edge.ts`. Never add `page.route` mocks or raise workers. The kit's own specs `auth` and `admin` do use `page.route`; they are generated and no example. | Shared state gets flaky, and a made-up answer keeps a test green on a broken contract. | `ui/playwright.config.ts` ("workers: 1"), `ui/e2e/edge.ts`, `ui/src/lib/testing/api.ts#fakeApi` | `ui/e2e/probe.spec.ts` (`throughEdge`) |
| **UI-07** | A probe is its channel and its destination, and has one idempotency key. While it is remembered, each try of it sends that key: after a lost answer, from a sheet that was opened again, and once its content was typed back. Other content is another probe with a new key, and so is whatever follows a probe that the API took. The open tab remembers one probe, from Send until its fate is known or another one is tried, also one that did not leave; a reload forgets it. A success that comes after the failure of a newer try is not told: the next Send of it says "Probe queued" and sends no second message. A form gets the probe for the person who sent it; after somebody else has signed in, a sheet over a page that has not loaded since can still show the address, and sending it is refused. The form's `submit` puts the probe's key over the one the kit's `once` gives each form, which an edit would not change. Without JavaScript the key stays in the form whatever is typed, so on `idempotency_conflict`, which means other content, the action sends once more with a new key. The action forwards `idempotency-key`, `x-forwarded-for: getClientAddress()` and the provider the person saw. An answer that may have been lost (the API's deadline, or a 5xx that is not the action's own) is `no_answer`; neither it nor a later failure of the same probe says that the probe was not sent. | A new key on a retry sends a duplicate, and the API refuses a used key with another body (`idempotency_conflict`); dropping XFF loses the person's address as the message's source. | `ui/src/routes/(app)/probe/last-probe.svelte.ts#lastProbe`, `#Probe`; `ui/src/routes/(app)/probe/+page.svelte#submit`, `#edited`; `ui/src/routes/(app)/probe/+page.server.ts#actions`; `ui/src/lib/server/commsgun.ts#probeRefusal`; `ui/src/lib/probe.ts#failedProbe`, `#probeFailure` | — |
| **UI-09** | A provider's API key goes one way. The form posts it and the action sends it on; no load, no `fail()` data and no log carries it, so a refused form comes back without it. An empty key on Edit means that the stored one stays. | The answer to a form post is a page, which a browser keeps in its history. | `ui/src/routes/(app)/providers/new/+page.server.ts#actions`, `ui/src/lib/providers.ts#providerValues`, `ui/src/routes/(app)/providers/page.test.ts` ("never returns the key") | `ui/src/routes/(app)/providers/new/+page.server.ts` |

## Norms (`UI-*`) — defaults & asymmetry guidance

| ID | Norm | Why | Evidence | Example |
|---|---|---|---|---|
| **UI-08** | Everything in `ui/src/` imports the app's own modules by relative path, with the `.js` extension. There is no `$lib` or `#lib` alias. | One style across every route, component and module, the kit's files included. | `ui/src/routes/(app)/+page.server.ts` ("'../../lib/filters.js'"), `ui/src/lib/components/ProviderUsage.svelte` ("'../types.js'") | `ui/src/routes/(app)/+page.server.ts` |

## Gotchas & scars

- **A failed or refreshed load never costs the person their choices** (commit `4c9a504`). With the facets down the
  filters keep the app and the error type of the URL as text fields, and an open filter sheet holds the refresh. Keep
  both when touching the filters or the refresh. Evidence: `ui/src/routes/(app)/page.test.ts` ("with facets down, the
  filters keep app and error type from the URL as text fields"), `ui/e2e/overview.spec.ts` ("an open filter sheet keeps
  its choices and holds the refresh").

## Candidate rules (unverified)

_None._

## Pointers

| What | Where |
|---|---|
| Server-only admin calls; what the dashboard changes; secrets server-only, constant-time, never in fixtures | root `CLAUDE.md` intro, Rules 4–5 |
| Check pipeline; `PW_CHROMIUM` names another Chromium | root `CLAUDE.md#Commands`; `ui/playwright.config.ts` |
| Pages, the overview's 30 s refresh, time formats | spec §7.3–7.4 |
| Sign-in, sessions, single sign-on, the design system | the kit: `.agents/tenantkit.md` |
| Runes forced | `ui/vite.config.ts` |

---
_Forged by [context-forge](https://github.com/davcs86/agent-plugins). It captures the
non-obvious — nothing here is invented; re-run `/context-constitution` to refresh after the code changes._
