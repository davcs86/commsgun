#!/usr/bin/env bash
# tenantkit: generated, do not edit
# Starts the API with fresh accounts, a stub OpenID provider, a test directory and the built UI on two origins, runs the UI's end-to-end tests, then stops the API for the api-down project. `visual [args]` runs the visual
# tests instead. Needs Go, pnpm and ui/ installed, and Docker and openssl.
# On a failure it prints the end of each log; with E2E_ARTIFACTS set it also copies the whole logs and Playwright's
# test-results (a screenshot and the error context of each failed test) there, for CI to keep.
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$PWD"

WORK="$(mktemp -d)"
API_PID=""
UI_PID=""
SECOND_UI_PID=""
ISSUER_PID=""
DIRECTORY="$WORK/directory"
DIRECTORY_SH="$PWD/scripts/directory.sh"
API_URL="http://127.0.0.1:9201"
export E2E_ORIGIN="http://localhost:${E2E_UI_PORT:-13000}"
# A second UI on its own origin, as a tenant's own test may start one: the harness's sign-in must work there too.
export E2E_SECOND_ORIGIN="http://localhost:${E2E_SECOND_UI_PORT:-13002}"

cleanup() {
  local code=$?
  [ -z "$UI_PID" ] || kill "$UI_PID" 2>/dev/null || true
  [ -z "$SECOND_UI_PID" ] || kill "$SECOND_UI_PID" 2>/dev/null || true
  [ -z "$API_PID" ] || kill "$API_PID" 2>/dev/null || true
  [ -z "$ISSUER_PID" ] || kill "$ISSUER_PID" 2>/dev/null || true
  bash "$DIRECTORY_SH" stop "$DIRECTORY" || true
  if [ "$code" -ne 0 ]; then
    for log in "$WORK"/*.log; do [ -f "$log" ] && { echo "== $log" >&2; tail -n 50 "$log" >&2; }; done
    if [ -n "${E2E_ARTIFACTS:-}" ] && mkdir -p "$E2E_ARTIFACTS"; then
      for log in "$WORK"/*.log; do [ ! -f "$log" ] || cp "$log" "$E2E_ARTIFACTS/" || true; done
      [ ! -d "$ROOT/ui/test-results" ] || cp -R "$ROOT/ui/test-results" "$E2E_ARTIFACTS/" || true
      echo "ui-e2e: the logs and test-results are in $E2E_ARTIFACTS" >&2
    fi
  fi
  rm -rf "$WORK"
}
trap cleanup EXIT

random() { head -c "$1" /dev/urandom | od -An -tx1 | tr -d ' \n'; }

wait_for() {
  local _
  for _ in $(seq 1 60); do
    if curl -fsS "$1" >/dev/null 2>&1; then return 0; fi
    sleep 0.5
  done
  echo "no 200 from $1 within 30 s" >&2
  return 1
}

go build -o "$WORK/api" ./api/cmd/commsgun-api
# The tenant's own settings that serve needs to start: scripts/smoke-contract.sh's SMOKE_ENV, as the smoke gives them,
# each exported unless the environment sets it. An entry's value is never printed.
SMOKE_ENV=()
SMOKE_SERVICES=()
if [ -f scripts/smoke-contract.sh ]; then
  # shellcheck source-path=SCRIPTDIR source=smoke-contract.sh
  . scripts/smoke-contract.sh
fi
for setting in "${SMOKE_ENV[@]}"; do
  name="${setting%%=*}"
  case "$name" in
  "$setting" | "" | [!A-Za-z_]* | *[!A-Za-z0-9_]*) echo "SMOKE_ENV in scripts/smoke-contract.sh has an entry that is not NAME=value" >&2; exit 1 ;;
  esac
  [ -n "${!name+set}" ] || export "${setting?}"
done
# serve needs SERVICE_KEYS while api/acl/roles.yaml declares service_classes: unless the environment gives its own, a
# throwaway key of each class, under the class's name, and of each service scripts/smoke-contract.sh's SMOKE_SERVICES
# names (name:class). No key is printed.
if [ -z "${SERVICE_KEYS:-}" ]; then
  classes="$(go tool tenantkit roles service-classes)" ||
    { echo "the service classes could not be read from api/acl/roles.yaml" >&2; exit 1; }
  keys="" named=" "
  for class in $classes; do
    keys+="${keys:+,}\"${class}\":{\"key\":\"$(random 24)\",\"class\":\"${class}\"}"
    named+="${class} "
  done
  for service in "${SMOKE_SERVICES[@]}"; do
    name="${service%%:*}" class="${service#*:}"
    valid=1
    case "$service" in *:*) ;; *) valid="" ;; esac
    case "$name" in "" | [!a-z]* | *[!a-z0-9_.-]*) valid="" ;; esac
    [ "${#name}" -le 64 ] || valid=""
    case " ${classes//$'\n'/ } " in *" ${class} "*) ;; *) valid="" ;; esac
    case "$named" in *" ${name} "*) valid="" ;; esac
    if [ -z "$valid" ]; then
      echo "SMOKE_SERVICES in scripts/smoke-contract.sh has an entry that is not name:class with a service name, a declared class and a name not used before" >&2
      exit 1
    fi
    keys+=",\"${name}\":{\"key\":\"$(random 24)\",\"class\":\"${class}\"}"
    named+="${name} "
  done
  [ -z "$keys" ] || export SERVICE_KEYS="{${keys}}"
fi
export DATA_DIR="$WORK/data"
mkdir "$DATA_DIR"
# The stub provider (ui/e2e/stub-issuer.ts) stands in for the platform's; its client is made up for this run.
export E2E_OIDC_ISSUER="http://127.0.0.1:${E2E_ISSUER_PORT:-13001}"
E2E_OIDC_CLIENT_ID="e2e-$(random 4)"
E2E_OIDC_CLIENT_SECRET="$(random 24)"
export E2E_OIDC_CLIENT_ID E2E_OIDC_CLIENT_SECRET
node ui/e2e/stub-issuer.ts >"$WORK/issuer.log" 2>&1 &
ISSUER_PID=$!
wait_for "$E2E_OIDC_ISSUER/healthz"
# The API reads the directory's settings (LDAP_*) from the environment.
bash "$DIRECTORY_SH" start "$DIRECTORY" commsgun
set -a
# shellcheck disable=SC1091 # written by directory.sh
. "$DIRECTORY/directory.env"
set +a
# tenantkit.yaml's directory: role refresh checks every single sign-on person against the directory, so each one the
# tests sign in as is there as the platform keeps them, under the platform's hidden sso-sub attribute.
bash "$DIRECTORY_SH" attribute "$DIRECTORY"
# uuid prints a random subject in the platform's form, which sso-sub holds.
uuid() {
  local h
  h="$(random 16)"
  printf '%s-%s-%s-%s-%s\n' "${h:0:8}" "${h:8:4}" "${h:12:4}" "${h:16:4}" "${h:20:12}"
}
# sso_person puts single sign-on person $1 with subject $2 in the directory: in sso_people, the tenant's group and the
# group of role $3 if given, the groups the stub provider gives them.
sso_person() {
  bash "$DIRECTORY_SH" person "$DIRECTORY" "$1" sso_people commsgun ${3:+"commsgun-$3"} >/dev/null
  bash "$DIRECTORY_SH" set-sub "$DIRECTORY" "$1" "$2"
}
# The tenant's own roles.yaml decides the roles people get: one that manages users (else any), and one that does not.
roles="$("$WORK/api" admin roles | grep -v '^{' | tail -n +2)"
manages='(^|,)tenantkit_users:manage(,|$)'
E2E_MANAGER_ROLE="$(awk -v m="$manages" '$2 ~ m { print $1; exit }' <<<"$roles")"
E2E_MEMBER_ROLE="$(awk -v m="$manages" '$2 !~ m { print $1; exit }' <<<"$roles")"
E2E_PERSON_ROLE="${E2E_MANAGER_ROLE:-$E2E_MEMBER_ROLE}"
[ -n "$E2E_PERSON_ROLE" ] || { echo "api/acl/roles.yaml declares no role" >&2; exit 1; }
# Says the role set was read, so a test may skip for a role the tenant lacks; without it the tests fail.
E2E_ROLES_READ=1
export E2E_MANAGER_ROLE E2E_MEMBER_ROLE E2E_PERSON_ROLE E2E_ROLES_READ
E2E_USERNAME="e2e-$(random 4)"
E2E_MEMBER_USERNAME="e2e-$(random 4)"
E2E_PASSWORD="$(random 16)"
E2E_CHANGER_USERNAME="e2e-$(random 4)"
E2E_CHANGER_PASSWORD="$(random 16)"
E2E_MEMBER_PASSWORD="$(random 16)"
export E2E_USERNAME E2E_PASSWORD E2E_CHANGER_USERNAME E2E_CHANGER_PASSWORD E2E_MEMBER_USERNAME E2E_MEMBER_PASSWORD
printf '%s\n' "$E2E_PASSWORD" | "$WORK/api" admin create "$E2E_USERNAME" --role "$E2E_PERSON_ROLE" >/dev/null
# create needs a role; the lock-out test needs E2E_USERNAME to be the only administrator.
local_accounts=("$E2E_CHANGER_USERNAME:$E2E_CHANGER_PASSWORD" "$E2E_MEMBER_USERNAME:$E2E_MEMBER_PASSWORD")
E2E_LINKER_USERNAME="e2e-$(random 4)"
E2E_LINKER_PASSWORD="$(random 16)"
export E2E_LINKER_USERNAME E2E_LINKER_PASSWORD
local_accounts+=("$E2E_LINKER_USERNAME:$E2E_LINKER_PASSWORD")
for who in "${local_accounts[@]}"; do
  printf '%s\n' "${who#*:}" | "$WORK/api" admin create "${who%%:*}" --role "$E2E_PERSON_ROLE" >/dev/null
  "$WORK/api" admin revoke "${who%%:*}" "$E2E_PERSON_ROLE" >/dev/null
done
# The one SSO person tests sign in as, made beforehand: external_accounts existing admits no one else.
E2E_SSO_USERNAME="e2e-$(random 4)"
E2E_SSO_SUBJECT="$(uuid)"
# The tests sign this person in with the group of the member role only (sso.spec.ts).
sso_person "$E2E_SSO_USERNAME" "$E2E_SSO_SUBJECT" "$E2E_MEMBER_ROLE"
export E2E_SSO_USERNAME E2E_SSO_SUBJECT
"$WORK/api" admin create-external "$E2E_SSO_USERNAME" --issuer "$E2E_OIDC_ISSUER" --subject "$E2E_SSO_SUBJECT" >/dev/null
# People linked to the provider beforehand, holding no role: the users screen's single sign-on actions are reached on
# the first (e2e/views.ts), and admin.spec.ts changes and unlinks the other two. linked prints the subject it gave $1.
linked() {
  local subject
  subject="$(uuid)"
  sso_person "$1" "$subject" >/dev/null
  "$WORK/api" admin create-external "$1" --issuer "$E2E_OIDC_ISSUER" --subject "$subject" >/dev/null
  printf '%s\n' "$subject"
}
E2E_LINKED_USERNAME="e2e-$(random 4)"
E2E_LINKED_SUBJECT="$(linked "$E2E_LINKED_USERNAME")"
E2E_UNLINK_USERNAME="e2e-$(random 4)"
linked "$E2E_UNLINK_USERNAME" >/dev/null
E2E_UNLINK_PLAIN_USERNAME="e2e-$(random 4)"
linked "$E2E_UNLINK_PLAIN_USERNAME" >/dev/null
export E2E_LINKED_USERNAME E2E_LINKED_SUBJECT E2E_UNLINK_USERNAME E2E_UNLINK_PLAIN_USERNAME

TOKEN="$(random 24)"
export OIDC_ISSUER="$E2E_OIDC_ISSUER"
AUDIT_KEY="$(random 24)" INTERNAL_API_TOKEN="$TOKEN" "$WORK/api" serve >"$WORK/api.log" 2>&1 &
API_PID=$!
wait_for "$API_URL/healthz"

(cd ui && pnpm build) >"$WORK/build.log" 2>&1
# The client address comes from X-Forwarded-For, as in the image: each failing sign-in test sends its own.
PORT="${E2E_UI_PORT:-13000}" ORIGIN="$E2E_ORIGIN" API_BASE_URL="$API_URL" INTERNAL_API_TOKEN="$TOKEN" \
  ADDRESS_HEADER=x-forwarded-for XFF_DEPTH=1 \
  OIDC_CLIENT_ID="$E2E_OIDC_CLIENT_ID" OIDC_CLIENT_SECRET="$E2E_OIDC_CLIENT_SECRET" SESSION_SEAL_KEY="$(random 24)" \
  node ui/build >"$WORK/ui.log" 2>&1 &
UI_PID=$!
PORT="${E2E_SECOND_UI_PORT:-13002}" ORIGIN="$E2E_SECOND_ORIGIN" API_BASE_URL="$API_URL" INTERNAL_API_TOKEN="$TOKEN" \
  ADDRESS_HEADER=x-forwarded-for XFF_DEPTH=1 \
  OIDC_CLIENT_ID="$E2E_OIDC_CLIENT_ID" OIDC_CLIENT_SECRET="$E2E_OIDC_CLIENT_SECRET" SESSION_SEAL_KEY="$(random 24)" \
  node ui/build >"$WORK/second-ui.log" 2>&1 &
SECOND_UI_PID=$!
wait_for "$E2E_ORIGIN/healthz"
wait_for "$E2E_SECOND_ORIGIN/healthz"

cd ui
if [ "${1:-}" = visual ]; then
  shift
  pnpm exec playwright test -c playwright.visual.config.ts --trace off "$@"
  exit
fi
pnpm exec playwright test --project api-up --project no-js --trace off "$@"
# Arguments select tests; the api-down project runs only in a full run.
[ "$#" -eq 0 ] || exit 0
kill "$API_PID"
wait "$API_PID" 2>/dev/null || true
API_PID=""
pnpm exec playwright test --project api-down --trace off
