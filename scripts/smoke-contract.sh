#!/usr/bin/env bash
# What scripts/smoke.sh and scripts/contract-smoke.sh call of commsgun's own contract. Yours: written once, never
# rewritten by tenantkit upgrade.
# The defaults call the generated sample; when your proto replaces it, name your own method, scope and tool here.
# shellcheck disable=SC2034 # scripts/smoke.sh and scripts/contract-smoke.sh read these

# A method the smoke's signed-in person may call (package.v1.Service/Method), and its JSON request. That person holds
# the role in api/acl/roles.yaml that manages users, or else the first that `commsgun-api admin roles` lists.
SMOKE_GUARDED_METHOD=commsgun.v1.CommsgunService/GetFacets
SMOKE_GUARDED_BODY='{}'

# With the mcp part: a scope from api/acl/roles.yaml for the person's access token, and a tool the token may call
# that succeeds with these arguments (a JSON object on one line).
SMOKE_MCP_SCOPE=items.read
SMOKE_MCP_TOOL=list_items
SMOKE_MCP_TOOL_ARGS='{}'

# Settings of your own that serve needs to start, as NAME=value, passed with -e to every docker run of the API image;
# by default the bind address (tenantkit.yaml's bind) of each of your listeners that starts while its variable is
# unset: all interfaces, with its port. For example: SMOKE_ENV=(REGION=eu "GREETING=hello there")
# commsgun's: COMMSGUN_CONFIG with one app per service class, named as the throwaway SERVICE_KEYS name their keys (app
# enqueues, smtp submits), the probe's app ops (keyed by SMOKE_SERVICES below; sms with no provider, so its probes are
# held, and 3 a minute, which the probe's rate-limit spec reaches), and the fake provider, so nothing leaves the host;
# CREDENTIALS_KEY is a test value. The Go serve tests read this list too (api/cmd/commsgun-api/settings_test.go).
SMOKE_ENV=(
  CREDENTIALS_KEY=smoke-test-credentials-key-not-a-secret
  ENQUEUE_ADDR=0.0.0.0:9200
  COMMSGUN_ALLOW_FAKE=1
  'COMMSGUN_CONFIG={"apps":[{"id":"app","channels":{"email":{"per_minute":60,"per_day":1000,"senders":["smoke@commsgun.test"],"default_sender":"smoke@commsgun.test"}}},{"id":"smtp","smtp_submission":true,"channels":{"email":{"per_minute":60,"per_day":1000,"senders":["smoke@commsgun.test"],"default_sender":"smoke@commsgun.test"}}},{"id":"ops","channels":{"email":{"per_minute":60,"per_day":1000,"senders":["probe@commsgun.test"],"default_sender":"probe@commsgun.test"},"sms":{"per_minute":3,"per_day":100}}}],"providers":{"email":{"name":"fake","per_minute":60,"per_day":1000},"sms":null}}'
)

# Services beyond one per class, as name:class, each given a throwaway key: the probe sends as app ops, and serve
# refuses a COMMSGUN_CONFIG app without a SERVICE_KEYS entry.
SMOKE_SERVICES=(ops:app)

# Read by scripts/contract-smoke.sh alone, which runs both images together with the API's listeners.
# The enqueue method, as METHOD path on ENQUEUE_ADDR's port, with X-Commsgun-App, a Bearer key and an Idempotency-Key.
SMOKE_ENQUEUE_METHOD='POST /v1/messages'
# The dummy key of each service class, made fresh for each run under the class's name as the smoke makes it, is the
# key of the COMMSGUN_CONFIG app of that name: class app enqueues as app app, class smtp submits as app smtp, from
# SMOKE_SMTP_SENDER, one of app smtp's senders.
SMOKE_ENQUEUE_APP=app
SMOKE_SMTP_APP=smtp
SMOKE_SMTP_SENDER=smoke@commsgun.test
# The SMTP binds: SMTP_ADDR starts the submission listener (tenantkit.yaml's bind, when_unset: off), with a throwaway
# TLS pair for SMOKE_SMTP_SERVER_NAME (platform-tenant.yml's smtp_tls server_name) where the manifest mounts it. Not in
# SMOKE_ENV: scripts/smoke.sh and the end-to-end run start no SMTP listener.
SMOKE_SMTP_SERVER_NAME=smtp.commsgun.invalid
SMOKE_SMTP_ENV=(
  SMTP_ADDR=0.0.0.0:9203
  SMTP_TLS_CERT_FILE=/smtp-tls/server.crt
  SMTP_TLS_KEY_FILE=/smtp-tls/server.key
)
