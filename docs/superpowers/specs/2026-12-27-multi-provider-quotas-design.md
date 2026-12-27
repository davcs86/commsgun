# Several email providers, each within its quota — design

> Status: approach chosen by the builder; the owner delegated design, implementation, review and merge and keeps only
> the deploy · 2026-12-27
> Builds on `2026-12-09-provider-readiness-cleanup-design.md`, which prepared the instance identity this uses.

## Intent

The owner adds Mailgun and Resend accounts in the dashboard, each with its access token and its quota (for example 10
emails a day, or 500 a month). commsgun spreads email over them round-robin and never sends more through one than its
quota allows. Several free plans then add up, and one provider's outage or refusal no longer stops email.

**Success:**

1. A provider added in the dashboard sends the next message, with no deploy and no restart.
2. With two providers that have quota left, consecutive messages alternate. When one is at its limit, paused, disabled
   or refused, the other takes every message.
3. No provider gets more messages in a UTC day or calendar month than its limits say.
4. A token is never readable again after it is saved: not through an RPC, a log, an error or a copy of the database.
5. Upgrading changes nothing until the owner acts: today's Resend account keeps sending with today's limits.

## Assumptions

Each is the builder's; the basis follows it.

1. **"Through the UI" makes the database the source of truth**, not the registry's `config.providers`. Two sources for
   one account would count its quota twice.
2. **Email only.** No SMS adapter exists; the tables and RPCs carry the channel so one can be added.
3. **Quota windows are UTC days and UTC calendar months.** Resend documents UTC days. Mailgun documents neither its time
   zone nor whether its day rolls. Where a provider counts differently, its own 429 still pauses it.
4. **Round-robin is unweighted:** one message each in turn, not in proportion to quota.
5. **A provider needs a day limit or a month limit** (or both); the minute limit defaults to 60.
6. **Quotas count what commsgun sent.** It cannot see what other software sent with the same account, or what was sent
   this month before the account was added.

## Approaches

| | Approach | Trade-off | |
|---|---|---|---|
| A | Providers in SQLite, tokens sealed with a key from the environment, managed by RPCs | One new generated secret at the edge; the database alone reveals nothing | **Chosen** |
| B | Providers in the registry, tokens in SOPS, the dashboard read-only | No new storage, but every change is a PR and a deploy; not what was asked | Rejected |
| C | Tokens in SQLite in clear | Least code; every backup copy then holds usable tokens | Rejected |

| | When a message gets its provider | Trade-off | |
|---|---|---|---|
| 1 | At enqueue, as today | Simple, but a message waits out its provider's pause while another provider is free | Rejected |
| 2 | When it is sent | The worker needs a rule for retries (Duplicates, below) | **Chosen** |

## Data (`0002_providers.sql`)

- **`providers`**: `(channel, id)` primary key, `type`, `label`, `domain`, `region`, `credential` (sealed),
  `per_minute`, `per_day`, `per_month` (null: no limit), `enabled`, `turn`, `created_at`, `updated_at`, `deleted_at`.
  Times are unix milliseconds like commsgun's other tables. A deleted row stays, without its credential, so old messages
  keep a provider name and its id is never reused.
- **`messages.pinned_until`** and **`attempts.provider`**, both nullable.
- **The month's usage is the sum of the provider's day counters**, so there is no second counter to keep in step. The
  sweep keeps provider day counters for 32 days instead of 2.

An id is `<type>-<8 hex>`; the imported provider keeps today's id (`resend`), so its counters, pauses and messages stay
valid (API-08).

**The first provider.** At start, `COMMSGUN_CONFIG.providers` is imported once per id, with `RESEND_API_KEY`. A row
that exists, also a deleted one, is never written again: after the first start the dashboard owns it, and changing
`RESEND_API_KEY` or the registry's limits has no effect.

## Credentials

- `CREDENTIALS_KEY` (generated, at least 32 characters) is required to start. The sealing key is derived from it with
  HKDF-SHA256.
- AES-256-GCM, a random nonce, a version byte, and the channel and id as additional data, so a sealed token cannot be
  moved to another row.
- No RPC returns a token. The edit form replaces it or leaves it.
- A token that cannot be unsealed (the key changed) makes only that provider unusable. The dashboard says so, and its
  messages stay due, so `/healthz/backlog` alerts when no other provider takes them.

## Sending

Each tick, per channel, the worker reads the enabled providers, longest without a turn first. In each round every
provider may send one message: it reserves a slot in its windows, claims the oldest due message it may take, and sends.
A provider with nothing due, no quota or a pause is out for that tick. The turn is written with the claim, so the order
survives a restart.

A provider that was saved, disabled or deleted since the tick read it is out until the next one, which reads it again.
The slot's own transaction checks that, and an answer to the old settings no longer pauses the new ones. A send that was
on its way when its provider was deleted ends normally.

With no enabled provider a channel's queued messages are held (`no_provider`), as today; enabling or adding one
releases them.

`messages.provider` is the provider that holds the message or last held it. Before the first claim it is only the one
next in turn.

### Duplicates

Moving a message to another provider after an unclear answer can deliver it twice. So:

- **A claim pins the message to its provider for 5 minutes**, written before the send, so a crash is covered.
- **A clear "not accepted" removes that pin**: a refusal, a 429, a 5xx other than 502 and 504, or a connection that
  never carried the request. The next provider in turn takes the message. An older pin stays: an earlier send of the
  same message may still have been accepted.
- **An unclear end keeps it**: a timeout, a connection lost after the request was written, 502, 504, a 2xx without an
  id, Resend's 409 for a request still running, a shutdown mid-send. The same provider retries. Resend answers a
  repeat from its idempotency key.
- **A retry does not extend it**, or a provider that only times out would keep the message through all its attempts. A
  crash restarts it: the message stays with its provider for 5 minutes from the send that was cut off.
- **After that any provider may take it.** A rare duplicate is better than a lost sign-in code.

Mailgun has no idempotency key. Every message carries a `Message-Id` made from its own id, so a repeat through Mailgun is
the same message to a mail client that compares ids, but it may arrive twice.

A provider whose send failed in a way worth a retry is out for the rest of the tick, so an outage does not use up
every due message's attempts.

### Refused messages

A refusal concerns one provider: a sender it has not verified, or content it does not take. So it no longer fails the
message at once. The attempt is recorded, that provider is skipped for that message, and the next takes it. The message
fails when every enabled provider refused it, also when the one it waited for is disabled or deleted. The exception is
`invalid_recipient`, which no provider would accept: it fails the message at once.

Mailgun accepts any From address, and one outside the account's domain then fails DMARC. So the adapter itself refuses a
sender whose organisational domain (public suffix list) differs from that of the Mailgun domain.

## Mailgun

- `POST /v3/<domain>/messages`, basic auth `api:<key>`, form fields `from`, `to`, `subject`, `text`, `html`,
  `h:Reply-To`, `h:Message-Id`; click and open tracking off. The base URL comes from the region, never from input.
- Mailgun documents 200, 400, 401, 420, 429 and 500 only, and not what an exhausted quota answers. Mapping:

| Answer | Meaning here |
|---|---|
| 2xx with an id | accepted |
| 400 | `invalid_recipient` when it names `to`, else a refusal (`provider_rejected`), as is a 413 |
| 401 | the provider pauses 10 minutes (`auth`) |
| 402, 403, 404, or a text "is not allowed to send" | the provider pauses 10 minutes (`account`); a text about authorized recipients (an unpaid account's) is a refusal of that message |
| 420, 429 | the provider pauses until the time the answer gives, at most 1 hour, else 1 minute |
| 408, 5xx, network | retry |

- Status: `POST /v1/analytics/logs` filtered by message id. The older Events API is deprecated. A domain sending key may
  not read logs; the message then stays `sent`.

## Contract

- RPCs `ListProviders` (`provider:read`), `CreateProvider`, `UpdateProvider`, `DeleteProvider` (`provider:manage`), both
  permissions on role `admin`.
- `ProviderStatus` gains `id`, `label`, `enabled` and `month`; a limit of 0 means none. There is one entry per provider,
  and an entry without a name for a channel with no enabled provider, which carries `held`.
- `Message.provider_label`, `Attempt.provider`, `Attempt.provider_label`, `ProbeChannel.provider_labels`.
- `ExpectedProvider.name` is refused when it is no enabled provider of the channel.
- `ProviderStatus.pause_reason` can also be `window_month`, `account`, and `credential` for a token that cannot be read.
- Create has no idempotency key. The name is unique per channel, so a repeat after a lost answer is `label_taken`.
- Update replaces the whole record except an empty token, which keeps the stored one. Delete erases the token at once.
- `platform-tenant.yml`: the generated secret `credentials_key` as `CREDENTIALS_KEY`. Nothing is removed.

Saving a provider clears its pause: the owner just changed what it was paused for, and a provider that still refuses
pauses itself again.

## Dashboard

`/providers` lists the providers with their limits; add and edit are sheets over it, delete asks first, and all of it
works without JavaScript. The overview shows usage per provider, with a bar for each of its limits. A message and its
attempts name their provider.

The overview's alert says that a channel is paused only when none of its enabled providers can send. While another one
sends, a limit that was reached is no event; a refused key or account is told, with the provider's name.

## Non-goals

Weighted or priority balancing, a circuit breaker, webhooks for delivery status, choosing a provider per app or per
probe, SMS adapters, and removing `RESEND_API_KEY` and `config.providers` from the edge contract (a later change, once
the import has run in production).

## Verification

1. The pipelines of `CLAUDE.md`, both smokes, the contract smoke and the rollback tests.
2. Tests for each success point and for each rule under Sending and Credentials, through the real store.
3. End-to-end tests that add a second provider in the dashboard and see consecutive messages alternate, and one at its
   limit left out.
4. The Mailgun adapter is tested against a stand-in made from its documentation. No real Mailgun account was available:
   the first real send is the owner's check.
