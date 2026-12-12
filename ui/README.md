# commsgun UI

SvelteKit app on `@hom3lab/tenant-kit-server` and `@hom3lab/tenant-kit-ui`. The kit's rules for it are in
`../.agents/tenantkit.md`.

## First run

CI and the image install with `pnpm install --frozen-lockfile`, so the first push fails until the lockfile is
committed. In this order:

1. `cd ui && pnpm install` writes `ui/pnpm-lock.yaml`.
2. Commit `ui/pnpm-lock.yaml`.
3. Push.

## Tests

From `ui/`, with Go, Node 24 and pnpm:

- `pnpm check`: types and Svelte.
- `pnpm test:e2e`: starts the API built from this checkout with fresh accounts and the built UI, then runs the
  end-to-end tests (Chromium; `pnpm exec playwright install chromium` once). The kit's own include axe on every kit
  page and sheet at 390, 980 and 1280 px, target and text sizes, and `palette.spec.ts`, which fails if
  `src/routes/layout.css` overrides a token outside the palette or breaks a contrast pair.
- `pnpm test:visual` compares screenshots with `e2e/visual/__screenshots__/<project>/` in six projects, each width
  of the design system in both themes: `light` and `dark` at 1280 px, `desktop-light` and `desktop-dark` at 980 px,
  `phone-light` and `phone-dark` at 390 px. `pnpm test:visual:update` writes them. Commit the baselines after
  looking at them.

## Deployment notes

- The edge runs the image as uid 10001 on a read-only root; the port is 9202, as `platform-tenant.yml` routes it.
- The image sets `ADDRESS_HEADER=x-forwarded-for` and `XFF_DEPTH=1`. That assumes exactly one trusted proxy in
  front, the edge's Caddy, which sends a single-entry `X-Forwarded-For`. Behind any other proxy chain the client
  address the API's sign-in limit counts by is wrong: set `XFF_DEPTH` in the `ui` service's env in
  `platform-tenant.yml` to the number of proxies.
- `ORIGIN`, `API_BASE_URL` and `INTERNAL_API_TOKEN` come from the manifest; the UI refuses to start without them.
