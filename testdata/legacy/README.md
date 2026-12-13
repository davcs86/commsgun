# Legacy fixtures

These SQLite databases were written by commsgun's own store code (`api/internal/store`: `Open`, `schema.sql`,
`migrations/0002_accounts.sql`) at the commit named in `../goldens/SOURCE`. Each one is `schema_version` 2. The kit
importer (Phase 5b Task 10) reads them as it will read the edge's `/legacy/commsgun.db`. They hold no real data: every
address is under `legacy.example`, and every key, token and password is a test value.

## Regenerate

```bash
cd api && go run ./tools/record-goldens               # rewrites these .db files, logical.sha256 and ../goldens
cd api && go run ./tools/record-goldens --self-test   # two runs must match
```

The writer is `api/tools/record-goldens/legacy.go`. Each file starts from an empty store, with `clock.Fake` at
`2026-12-01T09:00:00Z`. UUIDs come from `uuid.SetRand` fed by a ChaCha8 stream seeded with the SHA-256 of the file
name, so the ids are the same on every run. Closing the store checkpoints the WAL into the file, and no `-wal` or `-shm`
is kept.

**Bytes vs content.** The files are not promised to be byte-reproducible:
- argon2id salts come from `crypto/rand`, so `commsgun-v2-users.db` differs on every run;
- the other two were byte-identical across two runs on one machine, but a different SQLite build may lay out pages
  differently.

Content is what is pinned. `logical.sha256` lists each file's `golden.LogicalSum`, the SHA-256 of a canonical dump:
- `sqlite_master` (type, name, table, SQL);
- every table's rows in rowid order, each value with its type;
- `users.password_hash` replaced by `<argon2id>` once it is checked to be an argon2id PHC string.

`TestLegacyFixturesMatchLogicalSums` (`api/cmd/commsgun-api/goldens_test.go`) holds the files to it.

| File | Logical SHA-256 |
|---|---|
| `commsgun-v2-empty.db` | `f1b068e39b987c933ce9e61625fb4e1fe121e52cf71e3501a3105c58c0327edf` |
| `commsgun-v2-messages.db` | `1a5f815cb58f05d0c418e3192bede4ff35414c0305173762e7f417084e419ff8` |
| `commsgun-v2-users.db` | `5e89f7bd8645882f158dd3062eb105b818c462a003e8c62960a11431ad342653` |

The files are in WAL mode (header bytes 18–19 are 2), as the edge's volume is, with `auto_vacuum` INCREMENTAL. Opening
one in place writes `-wal` and `-shm` beside it, so tests should open a copy, or open it read-only with
`immutable=1`.

## `commsgun-v2-empty.db`

The schema and `schema_version` = 2, with no other rows.

## `commsgun-v2-messages.db`

It holds every `model.State`, written through the same store calls the worker makes:
- `ProviderReserve` and `ClaimDue`;
- `RecordAttempt` with `worker.Backoff` at jitter 0.5;
- `RecordPoll`, `ExpireDue` and `PauseProvider`.

It has 13 requests, 14 messages, 15 attempts, 30 `rate_counters` rows and one provider pause.

| Request key | App | Recipient | State | Attempts | Notes |
|---|---|---|---|---|---|
| `legacy-failed-retries` | xstockstrat | retries@ | failed | 8 | 8 retryable attempts (503 `internal_server_error`); `error_type` `provider_unavailable`; bodies cleared |
| `legacy-failed-permanent` | xstockstrat | permanent@ | failed | 1 | permanent 422 `validation_error`; `error_type` `invalid_recipient` |
| `legacy-sent` | xstockstrat | sent@ | sent | 1 | accepted (`re_legacy_1`); one pending poll, so `poll_count` 1 and `next_poll_at` set |
| `legacy-delivered` | xstockstrat | delivered@ | delivered | 1 | accepted, then polled delivered |
| `legacy-bounced` | xstockstrat | bounced@ | bounced | 1 | `error_type` `bounced` |
| `legacy-complained` | xstockstrat | complained@ | complained | 1 | `error_type` `complained` |
| `legacy-failed-rejected` | xstockstrat | failed-rejected@ | failed | 1 | accepted, then polled rejected; `error_type` `provider_rejected` |
| `legacy-expired` | ops | expired@ | expired | 0 | `expires_at` passed while queued |
| `legacy-queued-retry` | xstockstrat-staging | retry@ | queued | 1 | after one retryable attempt; `next_attempt_at` ahead |
| `legacy-sending` | xstockstrat-staging | sending@ | sending | 0 | claimed; `locked_until` set |
| `legacy-queued-two` | xstockstrat | first@, second@ | queued ×2 | 0 | one request, two messages |
| `smtp/<sha256 of <legacy-reset@legacy.example>>` | authelia | user@ | queued | 0 | an SMTP submission's key; display-name sender, `reply_to`, `expires_at` an hour ahead |
| `legacy-sms-held` | xstockstrat | +15550100001 | queued | 0 | SMS, `hold_reason` `no_provider`, no provider |

Other details:
- Email messages have provider `resend`; `source_ip` is `192.0.2.10` throughout.
- The pause is `provider:email:resend` with reason `rate_limit`.
- The app ids are today's four (OQ-3).

## `commsgun-v2-users.db`

All users have role `admin`, and every password is `legacy-fixture-password-not-a-secret` (argon2id, the repo's
`password` package with its default parameters). The identities' issuer is `https://auth.legacy.example`. Each user's
"kit name" below is what `importer.RenameUsername` gives (homelab-tenant-kit `go/importer/rename.go`, the pattern
`^[a-z0-9][a-z0-9._-]{0,63}$`). Names the pattern accepts are kept first, and the others are renamed in rowid order.
This was checked by running the kit's function on these ids.

| Username | Id | Disabled | SSO identity | Session | Kit name |
|---|---|---|---|---|---|
| `admin` | `f7623697-e0ba-42e7-a1be-f9a7739bf3b0` | no | none | local | `admin` |
| `alice` | `57aea77a-d014-44d4-aa47-88924b536b5a` | no | `sub-alice` | oidc | `alice` |
| `bob` | `e9a0ac2e-5a53-430d-8ada-8f2e4f7a0b9a` | yes | none | none | `bob` |
| `dave` | `373eb88b-362c-46cd-9c5b-aea7221c9523` | yes | `sub-dave` | none | `dave` |
| `_alice` | `a05f92bd-a7c4-40d6-a681-db1087b67fa1` | no | none | none | `alice-a05f92` (strip, then collides with `alice`) |
| `.ops` | `50f9576c-6dc6-4548-88ab-e69ec968a369` | no | none | none | `ops` (strip) |
| `-carol.sso` | `722baa55-fadf-4024-9f69-f1da62dd66cb` | no | `sub-carol` | none | `carol.sso` (strip) |

Sessions are not carried by the import (§4.3.6). The fixture has them so the importer is shown to skip them. Their
token hashes are the SHA-256 of `legacy-fixture-session-<username>`.

No user here is one the rule cannot resolve, such as `___`, which commsgun accepts and the strip empties. Such a user
would make the import refuse this whole fixture, so a separate fixture should cover it if Task 10 wants that case.
