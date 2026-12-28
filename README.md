# commsgun

A small email and SMS delivery hub for a homelab. Apps POST a message to one HTTP endpoint; commsgun queues
it durably in SQLite, sends it through a provider within the app and provider rate limits, tracks bounces,
and shows the outcome on a dashboard. The dashboard also manages the providers and the people who may sign in, and sends
a fixed "hello world" probe as app `ops`.

- Using it: the [guide](https://github.com/davcs86/commsgun/wiki), with pictures of every page (the data in them is invented).
- Where it runs and how it is built with AI agents:
  [How this is built](https://github.com/davcs86/homelab-platform/blob/main/docs/how-this-is-built.md). Sign-in, roles, storage
  and the design system come from [homelab-tenant-kit](https://github.com/davcs86/homelab-tenant-kit).

Two images, built from this repo:

| Image | Source | Ports |
|---|---|---|
| `ghcr.io/davcs86/commsgun-api` | `api/` (Go) | 9200 enqueue, 9201 admin (internal only), 9203 SMTP submission (off by default) |
| `ghcr.io/davcs86/commsgun-ui` | `ui/` (SvelteKit) | 9202 dashboard |

The enqueue port has no TLS and is meant for a private network (the tailnet). Design: `docs/superpowers/specs/`.

## Enqueue contract

```sh
curl -X POST http://localhost:9200/v1/messages \
  -H 'X-Commsgun-App: myapp' \
  -H 'Authorization: Bearer <that app key>' \
  -H 'Idempotency-Key: 2026-11-13-alert-42' \
  -H 'Content-Type: application/json' \
  -d '{"channel":"email","to":["a@example.com"],"subject":"Hello","text":"Hi"}'
```

SMS: `{"channel":"sms","to":["+15551234567"],"body":"Hi"}`. One message is created per recipient (1 to 10
recipients). `from`, `html`, `reply_to` and `expires_at` are optional for email; `expires_at` defaults to 24 hours
after enqueue.

| Status | Meaning |
|---|---|
| 202 | queued; `{"request_id","message_ids","duplicate":false}` |
| 200 | same `Idempotency-Key` and body as an earlier request; same ids, `"duplicate":true` |
| 401 | missing or unknown app, or wrong key (same body for every cause) |
| 403 | channel not enabled for this app |
| 409 | key reused with a different body |
| 413 | body over 256 KiB |
| 422 | invalid body, sender not allowed, bad recipient; an unknown field is `{"error":"unknown_field","field":"<name>"}` |
| 429 | app over its per-minute or per-day limit; `Retry-After` |
| 503 | too many requests in flight or queue full; `Retry-After`, retry with the same key |

`GET /healthz` is 200 while the database answers and the worker is ticking; `GET /healthz/backlog` is 503 when a
sendable message has waited more than 15 minutes.

## Configuration

API (`ghcr.io/davcs86/commsgun-api`):

| Env var | Meaning |
|---|---|
| `COMMSGUN_CONFIG` | JSON: `apps` (id, per-channel `per_minute`, `per_day`, `senders`, `default_sender`; optional `smtp_submission` (default `false`; `true` makes the app SMTP-only) and `send_window_seconds` (SMTP `expires_at`, 1 to 86400, default 86400)) and `providers` (per channel: `{"name","per_minute","per_day"}` or `null` to hold messages) |
| `SERVICE_KEYS` | JSON: one entry per app of `COMMSGUN_CONFIG`, under its id: `{"key","class"}`, with a key of at least 32 characters and class `app` (enqueue) or `smtp` (SMTP submission) |
| `CREDENTIALS_KEY` | At least 32 characters; seals the providers' API keys in the database. With another value the stored ones are unreadable and must be entered again |
| `RESEND_API_KEY` | Resend key; required when the email provider is `resend`. Read only by the first start's import (below) |
| `INTERNAL_API_TOKEN` | At least 32 characters; shared with the dashboard |
| `AUDIT_KEY` | At least 32 characters; keys the hash that a refused sign-in's audit line holds instead of the username |
| `DATA_DIR` | SQLite directory, default `/data` (the only writable path) |
| `COMMSGUN_ALLOW_FAKE` | `1` permits the `fake` provider (tests and smoke only) |
| `AUTH_MODE` | `both` (default), `local` (password only) or `oidc` (SSO only); the API enforces it |
| `OIDC_ISSUER` | The SSO provider's URL; required unless `AUTH_MODE` is `local` |
| `LDAP_URL`, `LDAP_BASE_DN`, `LDAP_BIND_DN`, `LDAP_BIND_PASSWORD`, `LDAP_CA_FILE` | The directory that people's roles come from, as groups `commsgun-<role>`; the platform sets them |
| `ENQUEUE_ADDR`, `ADMIN_ADDR` | The IP address to listen on, optionally with the port (`:9200`, `:9201`), which cannot be changed; unset means all interfaces |
| `SMTP_ADDR` | The same for SMTP submission (`:9203`); unset (default) turns it off |
| `SMTP_TLS_CERT_FILE`, `SMTP_TLS_KEY_FILE` | Paths to PEM files for STARTTLS, read once at start; required with `SMTP_ADDR`, refused without |

The process refuses to start on an invalid config, including an app without a `SERVICE_KEYS` entry or a key shorter than
32 characters.

### Providers

Email goes through the providers of the dashboard's **Providers** page (Resend, Mailgun), one message each in turn. Each
has its API key and its limits: a minute, and a day, a month or both. One that has reached a limit, is paused or is
disabled is left out until it can send again. A change applies to the next message, without a restart.

- `COMMSGUN_CONFIG.providers` and `RESEND_API_KEY` are imported once, on the first start. After that the dashboard owns
  the provider, and changing either has no effect.
- Limits count what commsgun sent, in UTC days and calendar months. An app's own limits still apply first.
- Every sender's domain must be verified with every provider. Mailgun is given only senders of its own domain's
  organisational domain, and a message that one provider refuses goes to the next.
- To report deliveries, a Resend key needs full access and a Mailgun key must read logs; a sending key only sends.
- Mailgun has no idempotency key, so a send whose answer was lost can arrive twice.

Dashboard (`ghcr.io/davcs86/commsgun-ui`):

| Env var | Meaning |
|---|---|
| `INTERNAL_API_TOKEN` | Same value as the API's |
| `API_BASE_URL` | The admin listener, for example `http://commsgun-api:9201` |
| `ORIGIN` | The dashboard's public origin; a request from any other origin gets 400 |
| `AUTH_MODE` | Same value as the API's |
| `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET` | SSO relying party; required unless `AUTH_MODE` is `local` |
| `SESSION_SEAL_KEY` | At least 32 characters; seals the SSO transaction cookie; required with the three above |

Sessions live in the API and end on logout, after 12 hours, or when the user is disabled, reset or unlinked. On the
dashboard, **Sent** counts messages the provider accepted in the range; **Delivered**, **Bounced** and the other outcomes are
confirmed later and counted by when that happened, so the chart stacks only those final outcomes.

The image takes the client address from `X-Forwarded-For` and trusts exactly one proxy (`ADDRESS_HEADER`, `XFF_DEPTH=1`): put
the dashboard behind a reverse proxy that sets that header itself.

## Accounts

People sign in with a password, through the SSO provider, or both (`AUTH_MODE`). A person who signs in through SSO gets
their roles from the directory's groups `commsgun-<role>`; someone with a password is given roles on the dashboard's **Users**
page or with the API binary's `admin` subcommand, which also creates the first person. It reads a password only from stdin:

```sh
docker compose run --rm -T commsgun-admin admin create <username> --role admin
```

`admin` without a verb prints every verb (`list`, `assign`, `disable`, `reset-password`, `link`, `unlink`, …). `commsgun-admin` is
the API image with the same volume and no network, as `platform-tenant.yml` declares it; never use
`docker compose run commsgun-api`, whose container would claim the service's addresses.

## Run locally

```sh
docker build -f api/Dockerfile -t commsgun-api:dev . && docker build -t commsgun-ui:dev ui
scripts/smoke.sh commsgun-api:dev                           # the API alone
scripts/ui-smoke.sh commsgun-ui:dev                         # the dashboard alone
scripts/contract-smoke.sh commsgun-api:dev commsgun-ui:dev  # both together on the fake provider, SMTP submission included
```

Tests, from the repository root (`AGENTS.md` lists every check):

```sh
go vet ./... && go test -race ./...
go tool tenantkit check && scripts/platform-manifest-test.sh
cd ui && pnpm install --frozen-lockfile && pnpm check && pnpm test:e2e
```

The end-to-end run needs Docker, `openssl` and `pnpm exec playwright install chromium`.
CI (`ci.yml`; `contract.yml` for the two images together) runs the same, then publishes both images on `main`.

## Release

Merging to `main` deploys nothing. CI builds both images, smoke-tests them together, pushes
`ghcr.io/davcs86/commsgun-api` and `ghcr.io/davcs86/commsgun-ui` (`:<sha>`, plus the moving tag `main`) and prints
both `@sha256:…` references in the `image` job's summary. The edge keeps running the digests pinned in the owner's
private config repo until they are changed there.

A change is live only after a second PR, in that config repo: the platform's `bump-tenants` workflow opens it (daily, or at
once from **Actions → bump-tenants → Run workflow** with `tenant` set to `commsgun`), and after it merges the owner
runs **Actions → deploy** there. The PR also carries `platform-tenant.yml` as it was at the images' commit: that file is
this app's manifest for the edge (env, ports, secrets, routes), so a change to the contract and the image that
implements it arrive together. A bump proposes nothing for a commit without the file. `scripts/platform-manifest-test.sh`
(CI's `api` job) checks it against the platform's schema and the Dockerfiles' `EXPOSE` lines. Every merge to
`main` publishes new digests, so a docs- or CI-only merge also produces a bump PR that changes nothing on the edge.
