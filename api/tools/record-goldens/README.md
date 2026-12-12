# record-goldens

Records what today's commsgun answers on the enqueue listener (9200, K1 and K4–K6), on the SMTP submission listener
(9203, K7) and on the Resend wire, plus the legacy SQLite fixtures. The kit port (Phase 5b Tasks 6–7, 9–10) is held to
them. It records in process from this commit's own `api/internal` packages, with no image and no container (Phase 5b
OQ-1). Hand-run only: CI runs the replay test, never the recorder, and the image's Dockerfile copies only `cmd/` and
`internal/`.

```bash
cd api
go run ./tools/record-goldens               # rewrites ../testdata/goldens and ../testdata/legacy/*.db
go run ./tools/record-goldens --self-test   # records twice into a temp dir and compares
```

It refuses to run when non-test code under `api/internal` or `api/cmd`, or `go.mod`/`go.sum`, differs from `HEAD`.
Recording again now records the kit listeners, so a re-recorded golden must equal the committed one.
`testdata/goldens/SOURCE` then names `HEAD`. `api/cmd/commsgun-api/goldens_test.go` replays every golden.

**Why `api/tools/`, not the plan's `tools/record-goldens/`.** Go lets only code under `api/` import `api/internal/...`.
`go.mod` is at `api/`, so a program at the repository root cannot build from those packages.

## What runs

Since Phase 5b Task 6, each case runs as `serve` builds commsgun on the kit, from nothing
(`internal/service/servicetest`):
- the kit's sqlite store in a temp dir, migrated (`migrations/0001_commsgun.sql`, schema version 2's tables);
- `clock.Fake` at `T0` = `2026-12-12T10:20:30.250Z`, through `service.Options`;
- `COMMSGUN_CONFIG` and `SERVICE_KEYS` from `golden/config.go`, read by `service.Open` (each app's key, class `smtp` for
  an `smtp_submission` app);
- a `worker.Worker` with jitter fixed at 0.5. Its Resend client is `provider.NewResend` aimed at an `httptest`
  stand-in.

It then runs the two `Serve` listeners `listeners.List` returns, each on its own socket: enqueue (with
`listeners.NotFound`) and SMTP submission, whose TLS files are a throwaway CA's certificate for `smtp.commsgun.test`.
The goldens were recorded from 8298d23 (`testdata/goldens/SOURCE`) with the legacy wiring; the replay holds the kit
listeners to those bytes.

All addresses are on 127.0.0.1, so `source_ip` is `127.0.0.1` unless `X-Forwarded-For` says otherwise.

## Golden format

`testdata/goldens/<family>/<case>.json` is `{setup?, request, response, stored?}`, in the shape of webhooks-mcp's
Phase 3 goldens.

- `setup`: actions in order, each with exactly one key:
  - `exchange` (an enqueue request and the answer it got);
  - `advance_ms` (the fake clock);
  - `tick_worker` (one `Worker.Tick`);
  - `close_db` (`Store.Close`);
  - `fill_queue` (that many queued messages through `Store.Enqueue`, for an app the config does not name);
  - `hold_smtp_sessions` (that many sessions held open after `EHLO`).
- `enqueue`, `health`: `request` is `method`, `path`, `headers` and `body`. The recorder writes it over a raw TCP
  connection, header names in sorted order after `host: commsgun.test`. It adds `content-length` for a body or a POST
  unless the golden sets one. `close_write: true` half-closes the connection after the body. `response` is `status`,
  every header but `Date` (names lower-cased) and `body`.
- `smtp`: `request.commands[i]` is answered by `response.replies[i]`. A command is written as is, CRLFs included, and
  its reply is every line of one SMTP reply, as sent. These markers are not sent:
  - `<connect>` dials and is answered by the greeting;
  - `<tls>` handshakes after `STARTTLS` and is answered by `<TLS 1.3>`, or by `<handshake failed>` if the handshake
    fails.

  The refusal of TLS below 1.2 is not a golden, because the client side would need an insecure TLS configuration
  (CodeQL `go/insecure-tls`). `api/internal/submission/server_test.go` covers it for this code; the kit rewrite
  needs its own test.

  A reply that ends at a closed connection ends in `<eof>`.
- `resend`: `setup` enqueues one message. Then one `tick_worker` runs. `request` is what the stand-in received:
  `method`, `path`, every header but `host`, and `body`. `response` is the stand-in's answer, served from the golden.
- `stored`: what the request wrote to `requests`, `messages`, `attempts`, `rate_counters` and `provider_pauses`. That
  is each row the request inserted or changed, keyed by table, in rowid order. A row is a column→value object. A BLOB
  is `hex:<hex>`, and times are today's integer milliseconds. `{}` means nothing was written. Health goldens have no
  `stored`: a health request that writes a row fails the recording.
- `request.repeat {unit, times}` replaces the one `{{repeat}}` in a body or command, so that the 256 KiB cases stay
  small.

## Normalisation

The run itself is deterministic: the fake clock, a fixed jitter, and one fresh store per case. What is still not fixed
is replaced, in the recorder and the replay alike:
- **Ids.** Each request id and message id in the case's database becomes `{{request_id:n}}` or `{{message_id:n}}`,
  numbered by rowid per kind. Any other UUID left in the output fails the recording.
- **`Date`** response headers are dropped. A `date` key left in the output fails the recording.
- **Secrets.** These are test values, and none of them is written:
  - a sent key is `{{key:<app>}}` (`{{key:wrong}}` for a wrong one);
  - SMTP `AUTH PLAIN` is `{{plain:<authzid>:<user>:<app>}}`;
  - Resend's `Authorization` is recorded as `Bearer {{resend_api_key}}` after the stand-in checks the key.

  Output holding any key fails the recording.
- The stand-in's `host` header (a random port) is not recorded.

`--self-test` records twice into two temp dirs:
- every golden file and `logical.sha256` must be byte-identical;
- each database must match by `golden.LogicalSum`;
- every fixture password hash must verify.

## Corpus

Derived from the code at `SOURCE`'s commit:
- `enqueue/`: `handler.go:24-45,100-134`, `validate.go:57-213`, `submit.go:45-171`, spec §6.2;
- `health/`: `health.go:21-67`, spec §6.8;
- `smtp/`: `server.go:23-181`, `message.go:35-123`, the reply table of spec §12.8;
- `resend/`: `provider/resend.go:45-73`.

Not recorded:
- the 503 for 32 requests in flight (the same answer as `unavailable_queue_full`, and not deterministic in process);
- SMTP `channel_not_allowed` (550) and the 451 4.3.0 defect, which no submission can reach: `MAIL` refuses an app with
  no email senders, and `BuildRequest` never builds a bad request.

The legacy fixtures are described in `testdata/legacy/README.md`.
