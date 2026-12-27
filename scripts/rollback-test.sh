#!/usr/bin/env bash
# The rollback end to end (tenant-kit migration spec §7.4; Phase 5b plan Task 13), on the real images and Docker
# volumes made from the committed legacy fixtures (testdata/legacy), never real data. Tenant-owned. Needs Linux, bash
# 5, Go, jq, sqlite3 (3.40 or later), sudo with unshare and setpriv, and a Docker daemon.
#   1. legacy (LEGACY_IMAGE, the release/legacy build the edge runs before the cutover) serves the fixtures' source;
#      three people sign in, so legacy holds live sessions at the cutover;
#   2. the kit (IMAGE) imports it with migrate --import and serves it, beside a test directory holding the fixture's
#      directory users; four requests are accepted on 9200, and the fake provider's one-a-day window sends one;
#   3. with the kit stopped: the admin CLI disables one person, revokes another's role, unlinks one, relinks one and
#      resets a password; one queued message is left as a worker leaves a lease at shutdown (sending) and one as it
#      leaves a retry (queued after an attempt), which the fake provider cannot produce on demand;
#   4. the runbook's rollback: the kit database copied with sqlite3 .backup, then scripts/rollback/*.sql run by the
#      host's sqlite3 as uid 10001 over the legacy volume, in private mount namespaces, as the runbook runs them;
#   5. legacy serves the result: it sends the one message still queued exactly once and nothing else, answers each of
#      the four requests again as a duplicate with the ids the kit gave, refuses every session from before the cutover,
#      the disabled, the role-revoked and the unlinked person and the old subject and password, and admits the
#      relinked subject and the new password.
# Prints PASS and FAIL lines, counts and the fixture's ids only: never a key, password or token.
set -euo pipefail

IMAGE="${1:?usage: rollback-test.sh <api-image> [<legacy-api-image>]}"
# The release/legacy build (commit 3f87991), the edge's commsgun_api_image pin before the cutover.
LEGACY_IMAGE="${2:-ghcr.io/davcs86/commsgun-api@sha256:26ab6897c9adffa854739c00ca3da957f695f69fe15e65911cab8aa65b4ab9b2}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
FIXTURES="${ROOT}/testdata/legacy"
CONFIG="${ROOT}/testdata/rehearsal/config.json"
DIRECTORY="${ROOT}/scripts/directory.sh"
# The fixtures' issuer and password (testdata/legacy/README.md).
ISSUER=https://auth.legacy.example
FIXTURE_PASSWORD="legacy-fixture-password-not-a-secret"
HARDENED=(--read-only --cap-drop ALL --security-opt no-new-privileges --user 10001:10001 --memory 128m --cpus 1)
IMPORT_ENV=(-e IMPORT_FROM=/legacy -e IMPORT_FILE=commsgun.db -e "OIDC_ISSUER=${ISSUER}")
# The fixture's users this test changes, by id, with their legacy and kit names.
ADMIN=f7623697-e0ba-42e7-a1be-f9a7739bf3b0     # admin, local
ALICE=57aea77a-d014-44d4-aa47-88924b536b5a     # alice, sub-alice: unlinked in the kit
ALICE2=a05f92bd-a7c4-40d6-a681-db1087b67fa1    # _alice (kit alice-a05f92), local: disabled in the kit
OPS=50f9576c-6dc6-4548-88ab-e69ec968a369       # .ops (kit ops), local: admin revoked in the kit
CAROL=722baa55-fadf-4024-9f69-f1da62dd66cb     # -carol.sso (kit carol.sso), sub-carol: relinked to sub-carol-2

random() { head -c "$1" /dev/urandom | od -An -tx1 | tr -d ' \n'; }
P="commsgun-rollback-test-$(random 6)"
WORK="$(mktemp -d)"
chmod 0700 "$WORK"
# The private mount points the host's sqlite3 runs over as uid 10001 (the runbook's $M).
M="$(mktemp -d)"
chmod 0755 "$M"
mkdir -m 0755 "$M/a" "$M/b"
CURRENT=""
DC=""

cleanup() {
  docker ps -aq --filter "name=^${P}" | xargs -r docker rm -f >/dev/null 2>&1 || true
  [ ! -f "${WORK}/directory/container" ] || bash "$DIRECTORY" stop "${WORK}/directory"
  docker volume ls -q --filter "name=^${P}-" | xargs -r docker volume rm >/dev/null 2>&1 || true
  rm -rf "$WORK"
  rmdir "$M/a" "$M/b" "$M" 2>/dev/null || true
}
trap cleanup EXIT

pass() { echo "PASS $1"; }
fail() {
  echo "FAIL $1${2:+: $2}" >&2
  [ -z "$CURRENT" ] || docker logs "$CURRENT" 2>&1 | tail -n 40 | sed 's/^/log| /' >&2 || true
  exit 1
}
secret() {
  local value
  value="$(random 24)"
  printf '%s\n' "$value" >>"${WORK}/secrets"
  printf '%s' "$value"
}

# --- helpers -------------------------------------------------------------------------------------------------------
VR="$(docker info --format '{{.DockerRootDir}}')/volumes"
# tool runs api/tools/legacy-source in the API image, hardened, without network.
tool() {
  local opts=()
  while [ "$1" != -- ]; do opts+=("$1"); shift; done
  shift
  docker run --rm --network none "${HARDENED[@]}" --tmpfs /tmp:size=64m --entrypoint /legacy-source \
    -v "${WORK}/legacy-source:/legacy-source:ro" "${opts[@]}" "$IMAGE" "$@"
}
# volume creates a volume owned by 10001 and prints its name.
volume() {
  local v="${P}-$1"
  docker volume create "$v" >/dev/null
  tool -v "${v}:/data" -- ls /data >/dev/null
  echo "$v"
}
# as_app <volume a> <volume b> <sqlite3 arguments...>: the host's sqlite3 as uid 10001 with no groups, the volumes'
# _data bound at $M/a and $M/b in a private mount namespace, as the runbook runs it (uid 10001 cannot traverse Docker's
# volume directories, and a root sqlite3 would leave -wal/-shm files the app cannot open).
as_app() {
  local a="$1" b="$2"
  shift 2
  sudo unshare --mount --propagation private -- sh -c \
    'mount --bind "$1" "$3/a" && mount --bind "$2" "$3/b" && shift 3 && exec setpriv --reuid=10001 --regid=10001 --clear-groups sqlite3 "$@"' \
    sh "${VR}/${a}/_data" "${VR}/${b}/_data" "$M" "$@"
}
# call <method> <url> [<body file>]: prints "<status> <body>" of a request made from the directory's network namespace,
# which every service here shares; the headers, keys and tokens among them, go by environment, never on a command line.
call() {
  local out
  out="$(HDRS="${HDRS:-}" METHOD="$1" URL="$2" docker exec -i -e HDRS -e METHOD -e URL "$DC" sh -c '
    set --
    IFS="
"
    for h in $HDRS; do set -- "$@" -H "$h"; done
    if [ "$METHOD" = GET ]; then exec curl -s --max-time 10 -w "\n%{http_code}" "$@" "$URL"; fi
    exec curl -s --max-time 10 -w "\n%{http_code}" -X "$METHOD" -H "Content-Type: application/json" "$@" --data-binary @- "$URL"' \
    <"${3:-/dev/null}" 2>/dev/null || true)"
  printf '%s %s' "${out##*$'\n'}" "${out%$'\n'*}"
}
until_status() { # url status step seconds
  local _ got
  for _ in $(seq 1 $((${4:-60} * 2))); do
    got="$(call GET "$1")"
    [ "${got%% *}" = "$2" ] && return 0
    sleep 0.5
  done
  fail "$3" "GET $1 never answered $2 within ${4:-60} s (last: ${got%% *})"
}
run() { # name, then docker options and the image's arguments
  local name="$1"
  shift
  CURRENT="${P}-${name}"
  docker run -d --name "$CURRENT" --network "container:${DC}" "$@" >/dev/null
}
stop() {
  docker stop -t 30 "$CURRENT" >/dev/null
  docker logs "$CURRENT" >"${WORK}/${CURRENT#"${P}"-}.log" 2>&1
  docker rm "$CURRENT" >/dev/null
  CURRENT=""
}
sends() { grep -c "\"msg\":\"send attempt\".*\"message_id\":\"$2\"" "$1" || true; }
kitcli() { # stdin, then the admin verb and its arguments
  docker run --rm -i --network none "${HARDENED[@]}" -v "${kitdata}:/data" -e AUTH_MODE=both -e "OIDC_ISSUER=${ISSUER}" \
    "$IMAGE" admin "$@"
}

# --- 0. Tools, keys, settings --------------------------------------------------------------------------------------
[ "$(docker inspect --format '{{.Config.User}}' "$IMAGE")" = 10001:10001 ] || fail "image user" "not 10001:10001"
for t in api/tools/legacy-source tools/soak; do
  (cd "$ROOT" && CGO_ENABLED=0 go build -trimpath -o "${WORK}/${t##*/}" "./${t}") || fail "${t}" "the tool does not build"
done
chmod 0755 "${WORK}/legacy-source"
# The kit's provider sends one email a day, so the other requests stay queued at the cutover; legacy's has no limit
# that matters here.
KIT_CONFIG="$(jq -c '.providers.email.per_minute = 1 | .providers.email.per_day = 1' "$CONFIG")"
KEYS="$(COMMSGUN_CONFIG="$KIT_CONFIG" "${WORK}/soak" service-keys)" || fail "service keys" "none made"
jq -r '.[].key' <<<"$KEYS" >>"${WORK}/secrets"
# Legacy's configuration carries each app's key in the app, as the registry did before the cutover: the same keys.
LEGACY_CONFIG="$(jq -c --argjson k "$KEYS" '.apps |= map(.key = $k[.id].key)' "$CONFIG")"
ADMIN_TOKEN="$(secret)"
NEW_PASSWORD="$(secret)"
(
  umask 077
  printf '%s\n' "INTERNAL_API_TOKEN=$(secret)" "AUDIT_KEY=$(secret)" "CREDENTIALS_KEY=$(secret)" \
    "SERVICE_KEYS=${KEYS}" "COMMSGUN_CONFIG=${KIT_CONFIG}" COMMSGUN_ALLOW_FAKE=1 ENQUEUE_ADDR=0.0.0.0:9200 \
    ADMIN_ADDR=0.0.0.0:9201 \
    >"${WORK}/kit.env"
  printf '%s\n' "ADMIN_API_TOKEN=${ADMIN_TOKEN}" "COMMSGUN_CONFIG=${LEGACY_CONFIG}" COMMSGUN_ALLOW_FAKE=1 AUTH_MODE=both \
    ENQUEUE_ADDR=0.0.0.0:9200 ADMIN_ADDR=0.0.0.0:9201 >"${WORK}/legacy.env"
)
KEY="$(jq -r '.xstockstrat.key' <<<"$KEYS")"

# The test directory, holding the fixture's enabled directory users as the platform writes them (import-smoke.sh).
DIR="${WORK}/directory"
bash "$DIRECTORY" start "$DIR" commsgun --network none
bash "$DIRECTORY" attribute "$DIR"
DC="$(sed -n 's/^DIRECTORY_CONTAINER=//p' "${DIR}/directory.env")"
(
  umask 077
  grep -E '^LDAP_(URL|BASE_DN|BIND_DN|BIND_PASSWORD)=' "${DIR}/directory.env"
  echo LDAP_CA_FILE=/ldap/ca.pem
) >"${WORK}/ldap.env"
sed -n 's/^LDAP_BIND_PASSWORD=//p' "${DIR}/directory.env" >>"${WORK}/secrets"
LDAP=(--env-file "${WORK}/ldap.env" -v "${DIR}/ca.pem:/ldap/ca.pem:ro")
# shellcheck disable=SC2016 # GraphQL variables are written $name: single quotes keep them from the shell
set_sub() {
  printf '{"query":"mutation($u: UpdateUserInput!){updateUser(user: $u){ok}}","variables":{"u":{"id":"%s","insertAttributes":[{"name":"sso-sub","value":["%s"]}]}}}' \
    "$1" "$2" | LLDAP_TOKEN="$(cat "${DIR}/token")" docker exec -i -e LLDAP_TOKEN "$DC" sh -c \
    'curl -fsS -H "Content-Type: application/json" -H "Authorization: Bearer $LLDAP_TOKEN" --data-binary @- http://127.0.0.1:17170/api/graphql' |
    grep -q '"ok":true' || fail "directory" "the sso-sub could not be written"
}
for sub in sub-alice sub-carol; do
  bash "$DIRECTORY" person "$DIR" "person-${sub}" sso_people commsgun commsgun-admin >/dev/null
  set_sub "person-${sub}" "$sub"
done
pass "settings, keys and the test directory with the fixture's two enabled directory users"

# --- 1. Legacy before the cutover: live sessions -------------------------------------------------------------------
legacy="$(volume legacy)"
tool -v "${FIXTURES}:/fixtures:ro" -v "${legacy}:/data" -- combine /fixtures/commsgun-v2-messages.db \
  /fixtures/commsgun-v2-users.db /data/commsgun.db >/dev/null
run legacy-before "${HARDENED[@]}" -v "${legacy}:/data" --env-file "${WORK}/legacy.env" "$LEGACY_IMAGE"
until_status http://127.0.0.1:9200/healthz 200 "legacy before"
HDRS="Authorization: Bearer ${ADMIN_TOKEN}"
login() { # kind body-json -> prints "<status> <token or body>"
  local got
  printf '%s' "$2" >"${WORK}/login.json"
  got="$(call POST "http://127.0.0.1:9201/admin/v1/sessions/$1" "${WORK}/login.json")"
  rm -f "${WORK}/login.json"
  printf '%s %s' "${got%% *}" "$(grep -o '"token":"[^"]*"' <<<"${got#* }" | cut -d'"' -f4)"
}
session_status() { # token -> status of GET /admin/v1/session
  local got
  got="$(HDRS="Authorization: Bearer ${ADMIN_TOKEN}"$'\n'"Commsgun-Session: $1" call GET http://127.0.0.1:9201/admin/v1/session)"
  printf '%s' "${got%% *}"
}
declare -A TOKEN
for who in admin alice; do
  got="$(login local "{\"username\":\"${who}\",\"password\":\"${FIXTURE_PASSWORD}\"}")"
  [ "${got%% *}" = 201 ] || [ "${got%% *}" = 200 ] || fail "legacy before" "${who} could not sign in (${got%% *})"
  TOKEN[$who]="${got#* }"
done
got="$(login oidc "{\"iss\":\"${ISSUER}\",\"sub\":\"sub-carol\"}")"
[ "${got%% *}" = 201 ] || [ "${got%% *}" = 200 ] || fail "legacy before" "carol could not sign in (${got%% *})"
TOKEN[carol]="${got#* }"
for who in admin alice carol; do
  printf '%s\n' "${TOKEN[$who]}" >>"${WORK}/secrets"
  [ "$(session_status "${TOKEN[$who]}")" = 200 ] || fail "legacy before" "${who}'s session is not live"
done
stop
pass "legacy serves the fixtures and holds three live sessions (admin and alice local, carol single sign-on)"

# --- 2. The kit: import, serve, four requests ----------------------------------------------------------------------
kitdata="$(volume kit)"
docker run --rm --network none "${HARDENED[@]}" -v "${kitdata}:/data" -v "${legacy}:/legacy:ro" "${IMPORT_ENV[@]}" \
  "$IMAGE" migrate --import >"${WORK}/import.out" 2>&1 || fail "import" "migrate --import exited $?"
grep -q '"msg":"import complete: marker written"' "${WORK}/import.out" || fail "import" "no marker written"
run kit "${HARDENED[@]}" -v "${kitdata}:/data" -v "${legacy}:/legacy:ro" "${IMPORT_ENV[@]}" --env-file "${WORK}/kit.env" \
  "${LDAP[@]}" "$IMAGE"
until_status http://127.0.0.1:9200/healthz 200 "kit serve" 120
declare -a REQ MSG
for n in 1 2 3 4; do
  printf '{"channel":"email","to":["rollback-%s@legacy.example"],"subject":"rollback %s","text":"rollback %s"}' \
    "$n" "$n" "$n" >"${WORK}/body-${n}.json"
  got="$(HDRS="X-Commsgun-App: xstockstrat"$'\n'"Authorization: Bearer ${KEY}"$'\n'"Idempotency-Key: rollback-${n}" \
    call POST http://127.0.0.1:9200/v1/messages "${WORK}/body-${n}.json")"
  [ "${got%% *}" = 202 ] || fail "kit enqueue" "request ${n} answered ${got%% *}"
  REQ[n]="$(jq -r .request_id <<<"${got#* }")"
  MSG[n]="$(jq -r '.message_ids[0]' <<<"${got#* }")"
  printf '%s\n' "${got#* }" >"${WORK}/accepted-${n}.json"
done
for _ in $(seq 1 60); do
  [ "$(docker logs "$CURRENT" 2>&1 | grep -c '"msg":"send attempt".*"outcome":"accepted"' || true)" -ge 1 ] && break
  sleep 0.5
done
sleep 3
stop
sent=()
for n in 1 2 3 4; do [ "$(sends "${WORK}/kit.log" "${MSG[n]}")" = 0 ] || sent+=("$n"); done
[ "${#sent[@]}" = 1 ] || fail "kit sends" "${#sent[@]} of the four were sent, not the one the window allows"
S="${sent[0]}"
others=()
for n in 1 2 3 4; do [ "$n" = "$S" ] || others+=("$n"); done
Q="${others[0]}" LEASED="${others[1]}" RETRY="${others[2]}"
pass "the kit imports and serves; four requests accepted (202), the one-a-day window sends one"

# --- 3. With the kit stopped: the admin CLI, and a lease and a retry left at shutdown --------------------------------
kitcli disable alice-a05f92 </dev/null >/dev/null 2>&1 || fail "kit cli" "disable failed"
kitcli revoke ops admin </dev/null >/dev/null 2>&1 || fail "kit cli" "revoke failed"
kitcli unlink alice --issuer "$ISSUER" </dev/null >/dev/null 2>&1 || fail "kit cli" "unlink failed"
kitcli relink carol.sso --issuer "$ISSUER" --subject sub-carol-2 </dev/null >/dev/null 2>&1 || fail "kit cli" "relink failed"
printf '%s\n' "$NEW_PASSWORD" | kitcli reset-password admin >/dev/null 2>&1 || fail "kit cli" "reset-password failed"
scratch="$(volume scratch)"
now_ms="$(date +%s%3N)"
as_app "$kitdata" "$scratch" -bail "$M/a/commsgun.db" "
  UPDATE messages SET state = 'sending', locked_until = ${now_ms} + 30000 WHERE id = '${MSG[LEASED]}' AND state = 'queued';
  UPDATE messages SET attempts = 1, next_attempt_at = ${now_ms} + 60000 WHERE id = '${MSG[RETRY]}' AND state = 'queued';
  INSERT INTO attempts (message_id, n, started_at, duration_ms, outcome, error_type, provider_status, provider_error, message)
    VALUES ('${MSG[RETRY]}', 1, ${now_ms}, 5, 'retryable', 'provider_unavailable', 503, 'unavailable', '');" \
  >/dev/null || fail "kit states" "the lease and the retry could not be written"
pass "admin CLI: disable, revoke, unlink, relink, reset-password; one message left sending and one queued after an attempt"

# --- 4. The rollback, as the runbook runs it -----------------------------------------------------------------------
kitcopy="$(volume kitcopy)"
as_app "$kitdata" "$kitcopy" -bail "$M/a/commsgun.db" ".backup '$M/b/commsgun.db'" || fail "rollback" "the kit copy failed"
cat "${ROOT}"/scripts/rollback/[0-9]*.sql |
  as_app "$legacy" "$kitcopy" -bail -batch "$M/a/commsgun.db" -cmd "ATTACH 'file:$M/b/commsgun.db?mode=ro' AS kit" \
    -cmd ".parameter set @now $(date +%s%3N)" >"${WORK}/rollback.out" 2>&1 || {
  sed 's/^/rollback| /' "${WORK}/rollback.out" >&2
  fail "rollback" "the SQL failed"
}
has() { grep -qxF "$1" "${WORK}/rollback.out" || { sed 's/^/rollback| /' "${WORK}/rollback.out" >&2; fail "rollback" "no line: $1"; }; }
has "requests carried: 4"
has "messages carried: 4 (queued 1, sent or final 1, failed at rollback 2)"
for n in "$LEASED" "$RETRY"; do has "request failed at rollback, not re-sent: ${REQ[n]}"; done
has "disabled (disabled): ${ALICE2} _alice"
has "disabled (no_role): ${ALICE} alice"
has "disabled (no_role): ${OPS} .ops"
has "unlinked: ${ALICE} alice"
has "relinked: ${CAROL} -carol.sso"
has "password replaced: ${ADMIN} admin"
# The three live sessions, and the fixture's own (expired) ones if legacy had not swept them.
grep -qE '^legacy sessions deleted: ([3-9]|[1-9][0-9]+)$' "${WORK}/rollback.out" || fail "rollback" "fewer than the three live sessions deleted"
has "rollback applied"
pass "the rollback carries the four requests, disables three people, unlinks, relinks, replaces a password, ends the sessions"

# --- 5. Legacy on the result ---------------------------------------------------------------------------------------
run legacy-after "${HARDENED[@]}" -v "${legacy}:/data" --env-file "${WORK}/legacy.env" "$LEGACY_IMAGE"
until_status http://127.0.0.1:9200/healthz 200 "legacy after"
for _ in $(seq 1 60); do
  [ "$(docker logs "$CURRENT" 2>&1 | grep -c "\"msg\":\"send attempt\".*\"message_id\":\"${MSG[Q]}\"" || true)" -ge 1 ] && break
  sleep 0.5
done
# Ten worker ticks more: nothing else goes out, and nothing twice.
sleep 10
for n in 1 2 3 4; do
  got="$(HDRS="X-Commsgun-App: xstockstrat"$'\n'"Authorization: Bearer ${KEY}"$'\n'"Idempotency-Key: rollback-${n}" \
    call POST http://127.0.0.1:9200/v1/messages "${WORK}/body-${n}.json")"
  [ "${got%% *}" = 200 ] || fail "duplicates" "request ${n} answered ${got%% *}, not 200"
  [ "$(jq -c '{request_id, message_ids, duplicate}' <<<"${got#* }")" = \
    "$(jq -c '{request_id, message_ids, duplicate: true}' "${WORK}/accepted-${n}.json")" ] ||
    fail "duplicates" "request ${n} is not answered as a duplicate with the kit's ids"
done
pass "legacy answers each of the four requests again as a duplicate (200) with the ids the kit gave"
for who in admin alice carol; do
  [ "$(session_status "${TOKEN[$who]}")" = 401 ] || fail "sessions" "${who}'s session from before the cutover is live"
done
pass "every session from before the cutover is refused (401)"
local_login() { login local "{\"username\":\"$1\",\"password\":\"$2\"}" | cut -d' ' -f1; }
[ "$(local_login _alice "$FIXTURE_PASSWORD")" = 401 ] || fail "access" "_alice, disabled in the kit, signs in"
[ "$(local_login .ops "$FIXTURE_PASSWORD")" = 401 ] || fail "access" ".ops, whose role the kit revoked, signs in"
[ "$(local_login admin "$FIXTURE_PASSWORD")" = 401 ] || fail "access" "admin signs in with the password the kit replaced"
case "$(local_login admin "$NEW_PASSWORD")" in 200 | 201) ;; *) fail "access" "admin's new password is refused" ;; esac
oidc_login() { login oidc "{\"iss\":\"${ISSUER}\",\"sub\":\"$1\"}" | cut -d' ' -f1; }
[ "$(oidc_login sub-alice)" = 403 ] || fail "access" "alice's unlinked subject signs in"
[ "$(oidc_login sub-carol)" = 403 ] || fail "access" "carol's old subject signs in"
case "$(oidc_login sub-carol-2)" in 200 | 201) ;; *) fail "access" "carol's relinked subject is refused" ;; esac
pass "legacy refuses the disabled, the role-revoked and the unlinked, the old subject and password; admits the relink and the new password"
stop
for n in 1 2 3 4; do
  want=0
  [ "$n" != "$Q" ] || want=1
  got="$(sends "${WORK}/legacy-after.log" "${MSG[n]}")"
  [ "$got" = "$want" ] || fail "sends" "legacy made ${got} send attempts for request ${n}'s message, not ${want}"
done
state="$(as_app "$legacy" "$scratch" -readonly "$M/a/commsgun.db" \
  "SELECT state || ':' || attempts FROM messages WHERE id = '${MSG[Q]}'")"
case "$state" in sent:1 | delivered:1) ;; *) fail "sends" "the queued message is ${state}, not sent once" ;; esac
pass "legacy sends the one message still queued exactly once, and nothing the kit sent or the rollback failed"

# --- 6. No secret in any log ---------------------------------------------------------------------------------------
for f in "${WORK}"/*.log "${WORK}/rollback.out" "${WORK}/import.out"; do
  if grep -qFf "${WORK}/secrets" "$f"; then fail "logs" "$(basename "$f") holds a secret"; fi
done
pass "logs hold no secret"
echo "rollback-test: ok"
