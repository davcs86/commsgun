# record-goldens

Records what today's commsgun answers on the enqueue listener (9200, K1 and K4–K6), on the SMTP submission listener
(9203, K7) and on the Resend wire, plus the legacy SQLite fixtures. The kit port (Phase 5b Tasks 6–7, 9–10) is held to
them. It records in process from this commit's own `api/internal` packages, with no image and no container (Phase 5b
OQ-1); `image-replay/` replays the corpus against the image ([below](#the-image-replay-oq-1)). Hand-run only: CI runs
the replay tests, never the recorder, and the image's Dockerfile copies only `cmd/` and `internal/`.

```bash
cd api
go run ./tools/record-goldens               # rewrites ../testdata/goldens and ../testdata/legacy/*.db
go run ./tools/record-goldens --self-test   # records twice into a temp dir and compares
```

It refuses to run when non-test code under `api/internal` or `api/cmd`, or `go.mod`/`go.sum`, differs from `HEAD`.
`testdata/goldens/SOURCE` then names `HEAD`. `api/cmd/commsgun-api/goldens_test.go` replays every golden.

**Why `api/tools/`, not the plan's `tools/record-goldens/`.** Go lets only code under `api/` import `api/internal/...`.
`go.mod` is at `api/`, so a program at the repository root cannot build from those packages.

## What runs

Each case starts from nothing:
- a fresh store in a temp dir (`store.Open`, so the schema and migrations are today's);
- `clock.Fake` at `T0` = `2026-12-12T10:20:30.250Z`;
- `COMMSGUN_CONFIG` from `golden/config.go`, read by `config.Load`.

It then serves:
- the enqueue mux as `main.go:92-97`, with `enqueue.NewHandler`, `health.Handler` and `notFound`. The recorder uses
  `golden.NotFoundReplica`. The replay passes `main.go`'s own `notFound`, and `TestRoutingGoldensReproducedByRun`
  replays the routing goldens against `run` itself.
- `submission.NewServer` with a throwaway CA and certificate for `smtp.commsgun.test`;
- a `worker.Worker` with jitter fixed at 0.5. Its Resend client is `provider.NewResend` aimed at an `httptest` stand-in.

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

## The image replay (OQ-1)

Phase 5b OQ-1 was resolved as: record in process, then replay the same corpus once against the preparatory image, so
the in-process recording is shown equal to the image's. `image-replay/` does that. `scripts/image-goldens.sh IMAGE`
builds it and runs it in a container of `IMAGE`, and `.github/workflows/image-goldens.yml` runs that against the
image the commit builds and against the published preparatory image named in `testdata/goldens/SOURCE`.

In the container:
- the user, the filesystem, the environment and `DATA_DIR=/data` are the image's;
- the entrypoint is `image-replay`. For each case it empties `/data` and starts the image's own `/commsgun-api` afresh;
- the API gets `golden/config.go`'s three variables, plus `SMTP_ADDR=:9203` with a certificate for
  `smtp.commsgun.test`, as `scripts/smoke.sh` sets them;
- `RunOn` drives the case. It is the recorder's own case flow, with the same `Send`, `PlaySMTP`, snapshot, `diff`,
  `Marshal` and normalisation, so each case must give the golden file byte for byte.

How each part of a case reaches the image:
- **Requests.** HTTP and SMTP go to `127.0.0.1:9200` and `:9203` from inside the container, so `source_ip` is
  `127.0.0.1` as in process.
- **The clocks.** The API runs with its vDSO hidden, under a seccomp filter that sends every `clock_gettime` of
  `CLOCK_REALTIME` and `CLOCK_MONOTONIC` to `image-replay`. That needs no capability and no change to the image.
  - The wall clock reads `T0` and moves only by `advance_ms`, as `clock.Fake` does in process.
  - The monotonic clock stands still, so the worker's and the poller's one-second tickers never fire on their own.
  - `tick_worker` moves the monotonic clock by one `WorkerTick`: the worker runs one tick at the fake time, where the
    recorder called `Worker.Tick`, and at no other time.
  - The `resend` request is that same tick.
- **Resend.** The API sends to `https://api.resend.com`. `--add-host` maps that name to `127.0.0.1`, and
  `image-replay` serves `golden.ResendStub` there over TLS. Its CA is the API's only trust root (`SSL_CERT_FILE`).
  With `--network none` nothing else is reachable.
- **`fill_queue`.** It runs `golden.EnqueueFill` through the `store` package on the API's database in `/data`.
- **`hold_smtp_sessions`.** It holds the sessions over SMTP, as in process.

Not replayed: the three `close_db` cases (`enqueue/internal_store_closed`, `health/backlog_db_closed`,
`health/healthz_db_closed`). The recorder calls `Store.Close` inside the API process, and nothing outside the
process can close its `*sql.DB`.

Two differences from in process. Neither shows in a replayed golden:
- `run` starts the worker, the poller and the sweep once each at start-up, on the empty database at `T0`. In process
  they never run. That leaves the worker's last tick at `T0`. Only a `/healthz` request with no `tick_worker` before
  it could see that, and every `/healthz` golden has one.
- The API's backoff jitter is random, where the recorder fixes it at 0.5. It only matters for a failed send, and
  no golden has one: the four Resend answers are 200.
