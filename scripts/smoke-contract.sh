#!/usr/bin/env bash
# What scripts/smoke.sh calls of commsgun's own contract. Yours: written once, never rewritten by tenantkit upgrade.
# The defaults call the generated sample; when your proto replaces it, name your own method, scope and tool here.
# shellcheck disable=SC2034 # scripts/smoke.sh reads these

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
# held, and 3 a minute, which the probe's rate-limit spec reaches), and the fake provider, so nothing leaves the host. The Go serve tests read this list too
# (api/cmd/commsgun-api/settings_test.go).
SMOKE_ENV=(
  ENQUEUE_ADDR=0.0.0.0:9200
  COMMSGUN_ALLOW_FAKE=1
  'COMMSGUN_CONFIG={"apps":[{"id":"app","channels":{"email":{"per_minute":60,"per_day":1000,"senders":["smoke@commsgun.test"],"default_sender":"smoke@commsgun.test"}}},{"id":"smtp","smtp_submission":true,"channels":{"email":{"per_minute":60,"per_day":1000,"senders":["smoke@commsgun.test"],"default_sender":"smoke@commsgun.test"}}},{"id":"ops","channels":{"email":{"per_minute":60,"per_day":1000,"senders":["probe@commsgun.test"],"default_sender":"probe@commsgun.test"},"sms":{"per_minute":3,"per_day":100}}}],"providers":{"email":{"name":"fake","per_minute":60,"per_day":1000},"sms":null}}'
)

# Services beyond one per class, as name:class, each given a throwaway key: the probe sends as app ops, and serve
# refuses a COMMSGUN_CONFIG app without a SERVICE_KEYS entry.
SMOKE_SERVICES=(ops:app)
