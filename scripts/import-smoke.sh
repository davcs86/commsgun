#!/usr/bin/env bash
# The import as the runbook rehearses it and serve runs it at cutover (migration spec §7.2–7.3; Phase 5b Task 11), on
# the real API image, over Docker volumes made from the committed legacy fixtures (testdata/legacy, written by the
# legacy code), never real data. Tenant-owned. Needs Linux, bash 5, Go and a Docker daemon.
#   1. one legacy source: the messages fixture with the users fixture's users, grown to the legacy limits (the
#      largest queue the legacy service keeps, as the importer's memory test writes it), built by
#      api/tools/legacy-source in the API image as uid 10001;
#   2. migrate --import-check, with --network none;
#   3. migrate --import-check --directory against a test directory (scripts/directory.sh, the platform's pinned image,
#      itself with --network none): refused while a directory user is missing, then passing;
#   4. migrate --import with --network none, 128m and one CPU (decision 25), its peak memory sampled
#      (scripts/mem-sampler.sh: cgroup anon + swap) and held under 75% of 128m; then --import-status, and the users as
#      the admin CLI lists them;
#   5. --import-status on a fresh volume: no marker, nothing created;
#   6. serve importing on its own (the directory pre-flight against the test directory), sampled under 75% of 128m
#      across a restart that imports nothing;
#   7. serve with the source gone and the marker present: ignored, enqueue serves;
#   8. the refusals source_missing, source_unknown, low_disk and source_changed: serve stays up on /healthz only.
# The renames: kit v1.3.3 prints none; v1.3.4 prints "renamed: <old> -> <new>" lines in --import-check and --import.
# The expected renames come from the fixture's own table (testdata/legacy/README.md), as RENAMES_PRINTED says.
# Prints PASS and FAIL lines, counts and enumerated codes only: never a key, password, token or user id.
set -euo pipefail

IMAGE="${1:?usage: import-smoke.sh <api-image>}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
FIXTURES="${ROOT}/testdata/legacy"
CONFIG="${ROOT}/testdata/rehearsal/config.json"
SAMPLER="${ROOT}/scripts/mem-sampler.sh"
DIRECTORY="${ROOT}/scripts/directory.sh"
# Since kit v1.3.4 (kit PR #69), --import-check and --import print one "renamed: <old> -> <new>" line per renamed user,
# and the smoke asserts they are exactly the fixture's renames, in order. Set it to no only on a kit before v1.3.4.
RENAMES_PRINTED=yes
# The fixtures' identities' issuer (testdata/legacy/README.md), which the importer holds them to (OQ-20).
ISSUER=https://auth.legacy.example
LIMIT=$((128 * 1024 * 1024))
MEMORY=128m
HARDENED=(--read-only --cap-drop ALL --security-opt no-new-privileges --user 10001:10001)
IMPORT_ENV=(-e IMPORT_FROM=/legacy -e IMPORT_FILE=commsgun.db -e "OIDC_ISSUER=${ISSUER}")

random() { head -c "$1" /dev/urandom | od -An -tx1 | tr -d ' \n'; }
P="commsgun-import-smoke-$(random 6)"
WORK="$(mktemp -d)"
chmod 0700 "$WORK"
CURRENT=""
SAMPLING=""
: >"${WORK}/logs"

cleanup() {
  [ -z "$SAMPLING" ] || kill "$SAMPLING" 2>/dev/null || true
  docker ps -aq --filter "name=^${P}" | xargs -r docker rm -f >/dev/null 2>&1 || true
  [ ! -f "${WORK}/directory/container" ] || bash "$DIRECTORY" stop "${WORK}/directory"
  docker volume ls -q --filter "name=^${P}-" | xargs -r docker volume rm >/dev/null 2>&1 || true
  rm -rf "$WORK"
}
trap cleanup EXIT

pass() { echo "PASS $1"; }

fail() {
  echo "FAIL $1${2:+: $2}" >&2
  # The API's log holds codes and counts only.
  [ -z "$CURRENT" ] || docker logs "$CURRENT" >&2 || true
  # The kernel's OOM-killer lines, if the runner lets us read them, tell a cgroup kill from any other SIGKILL.
  sudo -n dmesg 2>/dev/null | grep -iE 'oom|killed process' | tail -n 20 | sed 's/^/kernel| /' >&2 || true
  exit 1
}

# Every secret of the run is in $WORK/secrets, one a line, so the logs can be searched for each.
secret() {
  local value
  value="$(random 24)"
  printf '%s\n' "$value" >>"${WORK}/secrets"
  printf '%s' "$value"
}

# tool runs api/tools/legacy-source in the API image, hardened, without network: docker options, --, its arguments.
tool() {
  local opts=()
  while [ "$1" != -- ]; do
    opts+=("$1")
    shift
  done
  shift
  docker run --rm --network none "${HARDENED[@]}" --tmpfs /tmp:size=64m --entrypoint /legacy-source \
    -v "${WORK}/legacy-source:/legacy-source:ro" "${opts[@]}" "$IMAGE" "$@"
}

# volume creates a volume owned by 10001 (first mounted where the image has /data, which Docker copies in with its
# owner) and prints its name.
volume() {
  local v="${P}-$1"
  docker volume create "$v" >/dev/null
  tool -v "${v}:/data" -- ls /data >/dev/null
  echo "$v"
}

# source builds the fixtures' one legacy source in volume $1 (/data/commsgun.db there).
source_in() {
  tool -v "${FIXTURES}:/fixtures:ro" -v "$1:/data" -- combine /fixtures/commsgun-v2-messages.db \
    /fixtures/commsgun-v2-users.db /data/commsgun.db
}

# kit runs the API image's command, hardened at 128m and one CPU, over data volume $1 and legacy volume $2 (read-only),
# with the extra docker options up to --, and prints its stdout and stderr. On a non-zero exit it also writes to stderr
# the exit code, Docker's OOMKilled and Error for the container, and the output's last 20 lines, which hold codes and
# counts only: the caller captures stdout, so without these a kill (137) leaves no trace in the job's log.
kit() {
  local data="$1" legacy="$2" opts=() name rc=0
  shift 2
  while [ "$1" != -- ]; do
    opts+=("$1")
    shift
  done
  shift
  name="${P}-kit-$(random 4)"
  docker run --name "$name" "${HARDENED[@]}" --memory "$MEMORY" --cpus 1 -v "${data}:/data" -v "${legacy}:/legacy:ro" \
    "${IMPORT_ENV[@]}" "${opts[@]}" "$IMAGE" "$@" >"${WORK}/kit.out" 2>&1 || rc=$?
  cat "${WORK}/kit.out"
  if [ "$rc" != 0 ]; then
    {
      echo "kit: $* exited ${rc}; $(docker inspect --format 'oom_killed={{.State.OOMKilled}} error={{json .State.Error}}' \
        "$name" 2>&1)"
      tail -n 20 "${WORK}/kit.out" | sed 's/^/kit|   /'
    } >&2
  fi
  docker rm "$name" >/dev/null 2>&1 || true
  return "$rc"
}

# sample starts the sampler on container $1; peak stops it and checks what it saw against 75% of 128m.
sample() {
  "$SAMPLER" --interval 0.05 "$@" >"${WORK}/sampler.out" &
  SAMPLING=$!
}
peak() { # step restarts-expected
  local line bytes samples restarts ooms
  if [ -n "$SAMPLING" ]; then
    kill -TERM "$SAMPLING" 2>/dev/null || true
    wait "$SAMPLING" || true
    SAMPLING=""
  fi
  line="$(cat "${WORK}/sampler.out")"
  echo "$line"
  bytes="$(sed -n 's/.* peak_bytes=\([0-9]*\) .*/\1/p' <<<"$line")"
  samples="$(sed -n 's/.* samples=\([0-9]*\) .*/\1/p' <<<"$line")"
  restarts="$(sed -n 's/.* restarts=\([0-9]*\) .*/\1/p' <<<"$line")"
  ooms="$(sed -n 's/.* oom_kills=\([0-9]*\) .*/\1/p' <<<"$line")"
  # Fail closed: a run over before the sampler read it measured nothing.
  [ "${samples:-0}" -ge 20 ] || fail "$1 memory" "only ${samples:-0} samples; nothing was measured"
  [ "${restarts:-}" = "$2" ] || fail "$1 memory" "the sampler saw ${restarts:-no} restarts, not $2"
  [ "${ooms:-}" = 0 ] || fail "$1 memory" "${ooms:-unknown} OOM kills"
  echo "$1 peak memory (anon + swap): $((bytes / 1048576)) MiB, $((bytes * 100 / LIMIT))% of ${MEMORY}" \
    "($((bytes * 100 / (96 * 1048576)))% of the manifest's 96m)"
  [ "$((bytes * 4))" -le "$((LIMIT * 3))" ] || fail "$1 memory" "peak ${bytes} bytes, over 75% of ${MEMORY}"
  pass "$1 peaks under 75% of ${MEMORY}"
}

# The fixture's users (testdata/legacy/README.md's commsgun-v2-users.db table), in its (rowid) order:
# "<username> <id> <disabled> <sso subject or none> <kit name>".
fixture_users() {
  awk -F'|' '
    /^## `commsgun-v2-users.db`/ { t = 1; next }
    /^## / { t = 0 }
    t && /^\| `/ {
      out = ""
      for (i = 2; i <= 7; i++) {
        if (i == 6) continue
        v = $i
        if (match(v, /`[^`]*`/)) v = substr(v, RSTART + 1, RLENGTH - 2); else { gsub(/^ +| +$/, "", v) }
        out = out (out == "" ? "" : " ") v
      }
      print out
    }' "${FIXTURES}/README.md"
}
fixture_users >"${WORK}/users"
[ -s "${WORK}/users" ] || fail "fixture users" "no users table in ${FIXTURES}/README.md"
# The renames the import applies, by the fixture's own table, in the users' order.
awk '$1 != $5 { print "renamed: " $1 " -> " $5 }' "${WORK}/users" >"${WORK}/renames"
[ -s "${WORK}/renames" ] || fail "fixture users" "the fixture's table renames no one"

# renames checks the renamed: lines of output $2 for step $1 against RENAMES_PRINTED.
renames() {
  local got
  got="$(grep '^renamed: ' <<<"$2" || true)"
  case "$RENAMES_PRINTED" in
  no) [ -z "$got" ] || fail "$1" "renamed: lines printed while RENAMES_PRINTED=no; on kit v1.3.4 set it to yes" ;;
  yes) [ "$got" = "$(cat "${WORK}/renames")" ] || fail "$1" "the renamed: lines are not the fixture's $(wc -l <"${WORK}/renames") renames" ;;
  *) fail "$1" "RENAMES_PRINTED must be yes or no" ;;
  esac
}

# --- 0. The image, the settings, the tool ------------------------------------------------------------------------
[ "$(docker inspect --format '{{.Config.User}}' "$IMAGE")" = 10001:10001 ] || fail "image user" "not 10001:10001"
for t in api/tools/legacy-source tools/soak; do
  (cd "$ROOT" && CGO_ENABLED=0 go build -trimpath -o "${WORK}/${t##*/}" "./${t}") || fail "${t}" "the tool does not build"
done
chmod 0755 "${WORK}/legacy-source"
CONFIG_JSON="$(tr -d '\n' <"$CONFIG")"
# Serve's dummy secrets, and a dummy key for each app of the configuration (tools/soak service-keys), in an env file,
# never on a command line.
KEYS="$(COMMSGUN_CONFIG="$CONFIG_JSON" "${WORK}/soak" service-keys)" || fail "service keys" "none made"
grep -o '"key":"[0-9a-f]*"' <<<"$KEYS" | cut -d'"' -f4 >>"${WORK}/secrets"
(
  umask 077
  printf '%s\n' "INTERNAL_API_TOKEN=$(secret)" "AUDIT_KEY=$(secret)" "CREDENTIALS_KEY=$(secret)" \
    "SERVICE_KEYS=${KEYS}" "COMMSGUN_CONFIG=${CONFIG_JSON}" COMMSGUN_ALLOW_FAKE=1 ENQUEUE_ADDR=0.0.0.0:9200 \
    ADMIN_ADDR=0.0.0.0:9201 \
    >"${WORK}/serve.env"
)

# --- 1. The legacy source ----------------------------------------------------------------------------------------
legacy="$(volume legacy)"
source_in "$legacy"
fill="$(tool -v "${legacy}:/data" -- fill /data/commsgun.db)"
counts="$(tool -v "${legacy}:/data" -- counts /data/commsgun.db)"
size="$(tool -v "${legacy}:/data" -- size /data/commsgun.db)"
users="$(sed -n 's/^rows users: //p' <<<"$counts")"
[ "$users" = "$(wc -l <"${WORK}/users")" ] || fail "legacy source" "${users} users, the fixture's table lists $(wc -l <"${WORK}/users")"
pass "the legacy source is the fixtures combined (${users} users), grown by $(sed -n 's/^added messages: //p' <<<"$fill") messages to ${size} bytes"
# The rehearsal checks free disk is at least four times the source; the import needs three and a margin.
root="$(docker info --format '{{.DockerRootDir}}')"
free="$(df -PB1 "$root" 2>/dev/null | awk 'NR == 2 { print $4 }')" || free=""
if [ -n "$free" ] && [ "$free" -lt $((4 * size)) ]; then
  fail "disk" "$((free >> 20)) MiB free under ${root}, under four times the source"
fi
# What --import must report: the carried tables' rows as the source has them; a local identity for every user beside
# the legacy identities; a directory role for each enabled user with an identity, an assigned role for each user
# without one (the fixture's table).
expected="$(
  grep -v -e '^rows users: ' -e '^rows identities: ' <<<"$counts"
  echo "rows users: ${users}"
  echo "rows identities: $((users + $(sed -n 's/^rows identities: //p' <<<"$counts")))"
  echo "rows directory_roles: $(awk '$3 == "no" && $4 != "none"' "${WORK}/users" | wc -l)"
  echo "rows assignments: $(awk '$4 == "none"' "${WORK}/users" | wc -l)"
)"
expected="$(sort <<<"$expected")"

# --- 2. --import-check ---------------------------------------------------------------------------------------------
data="$(volume data)"
out="$(kit "$data" "$legacy" --network none -- migrate --import-check)" || fail "import-check" "exit $?"
grep -qx "source schema_version 2" <<<"$out" || fail "import-check" "the source is not identified as schema_version 2"
grep -qx "problems: 0" <<<"$out" || fail "import-check" "problems found"
renames "import-check" "$out"
pass "migrate --import-check identifies schema_version 2 with no problem (renames printed: ${RENAMES_PRINTED})"

# --- 3. --import-check --directory --------------------------------------------------------------------------------
DIR="${WORK}/directory"
bash "$DIRECTORY" start "$DIR" commsgun --network none
bash "$DIRECTORY" attribute "$DIR"
DC="$(sed -n 's/^DIRECTORY_CONTAINER=//p' "${DIR}/directory.env")"
# The directory's settings for the API, its CA where the API reads it; the bind password stays in env files.
(
  umask 077
  grep -E '^LDAP_(URL|BASE_DN|BIND_DN|BIND_PASSWORD)=' "${DIR}/directory.env"
  echo LDAP_CA_FILE=/ldap/ca.pem
) >"${WORK}/ldap.env"
sed -n 's/^LDAP_BIND_PASSWORD=//p' "${DIR}/directory.env" >>"${WORK}/secrets"
LDAP=(--env-file "${WORK}/ldap.env" -v "${DIR}/ca.pem:/ldap/ca.pem:ro")

# set_sub writes person $1's sso-sub as the platform does (directory.sh set-sub takes UUIDs only; the fixture's
# subjects are sub-<name>), with the directory administrator's token by environment.
# shellcheck disable=SC2016 # GraphQL variables are written $name: single quotes keep them from the shell
set_sub() {
  case "$2" in "" | *[!a-z0-9-]*) fail "directory" "a subject outside [a-z0-9-]" ;; esac
  printf '{"query":"mutation($u: UpdateUserInput!){updateUser(user: $u){ok}}","variables":{"u":{"id":"%s","insertAttributes":[{"name":"sso-sub","value":["%s"]}]}}}' \
    "$1" "$2" | LLDAP_TOKEN="$(cat "${DIR}/token")" docker exec -i -e LLDAP_TOKEN "$DC" sh -c \
    'curl -fsS -H "Content-Type: application/json" -H "Authorization: Bearer $LLDAP_TOKEN" --data-binary @- http://127.0.0.1:17170/api/graphql' |
    grep -q '"ok":true' || fail "directory" "the sso-sub could not be written"
}
# add_person adds the fixture's n-th enabled directory user (an enabled user with an identity): in sso_people, the
# tenant's group and its role group, with the fixture's subject as sso-sub.
add_person() {
  local sub
  sub="$(awk '$3 == "no" && $4 != "none" { print $4 }' "${WORK}/users" | sed -n "${1}p")"
  [ -n "$sub" ] || fail "directory" "the fixture has no enabled directory user $1"
  bash "$DIRECTORY" person "$DIR" "person-$1" sso_people commsgun commsgun-admin >/dev/null
  set_sub "person-$1" "$sub"
}
directory_users="$(awk '$3 == "no" && $4 != "none"' "${WORK}/users" | wc -l)"
[ "$directory_users" -ge 2 ] || fail "directory" "the fixture has fewer than two enabled directory users"
add_person 1
missing="$(awk '$3 == "no" && $4 != "none" { print $2 }' "${WORK}/users" | sed -n 2p)"
check_dir() { kit "$data" "$legacy" --network "container:${DC}" "${LDAP[@]}" -- migrate --import-check --directory; }
if out="$(check_dir)"; then fail "import-check --directory" "passed with a directory user missing"; fi
grep -qx "directory pre-flight" <<<"$out" || fail "import-check --directory" "no directory pre-flight ran"
grep -qx "rows directory_mismatched: 1" <<<"$out" || fail "import-check --directory" "not one mismatch counted"
grep -qx "directory_unresolved ${missing}" <<<"$out" || fail "import-check --directory" "the missing user is not the one named"
grep -q "refused: directory_mismatch" <<<"$out" || fail "import-check --directory" "not refused directory_mismatch"
pass "migrate --import-check --directory refuses directory_mismatch while a directory user is missing"
for n in $(seq 2 "$directory_users"); do add_person "$n"; done
out="$(check_dir)" || fail "import-check --directory" "refused with every directory user present"
[ "$(sed -n '/^directory pre-flight$/,$p' <<<"$out" | grep -cx 'problems: 0')" = 1 ] ||
  fail "import-check --directory" "the directory pre-flight found problems"
pass "migrate --import-check --directory passes against the test directory (${directory_users} directory users)"

# --- 4. --import, sampled ------------------------------------------------------------------------------------------
began=$SECONDS
docker run -d --name "${P}-import" --network none "${HARDENED[@]}" --memory "$MEMORY" --cpus 1 -v "${data}:/data" \
  -v "${legacy}:/legacy:ro" "${IMPORT_ENV[@]}" "$IMAGE" migrate --import >/dev/null
CURRENT="${P}-import"
sample --once "$CURRENT"
rc="$(docker wait "$CURRENT")"
took=$((SECONDS - began))
out="$(docker logs "$CURRENT" 2>&1)"
[ "$rc" = 0 ] || fail "import" "migrate --import exited ${rc}"
peak "migrate --import" 0
docker rm "$CURRENT" >/dev/null
CURRENT=""
[ "$(grep '^rows ' <<<"$out" | sort)" = "$expected" ] || fail "import" "the counts are not the source's"
grep -qx "problems: 0" <<<"$out" || fail "import" "problems found"
grep -q '"msg":"import complete: marker written"' <<<"$out" || fail "import" "no line: import complete: marker written"
grep -qx "directory pre-flight: skipped, no directory settings (LDAP_URL)" <<<"$out" ||
  fail "import" "the directory pre-flight was not skipped without the directory's settings"
renames "import" "$out"
pass "migrate --import carries every row in ${took} s: $(grep '^rows ' <<<"$out" | sed 's/^rows //' | paste -sd, - | sed 's/,/, /g')"
out="$(kit "$data" "$legacy" --network none -- migrate --import-status)" || fail "import-status" "exit $?"
[ "$(head -n 1 <<<"$out")" = "marker present" ] || fail "import-status" "no marker after the import"
pass "migrate --import-status: marker present"
listed="$(kit "$data" "$legacy" --network none -- admin list | awk 'NR > 1 && !/^{/ { print $1 }' | sort)"
[ "$listed" = "$(awk '{ print $5 }' "${WORK}/users" | sort)" ] || fail "import" "the kit's usernames are not the fixture's kit names"
pass "the admin CLI lists the fixture's $(wc -l <<<"$listed") users by their kit names ($(wc -l <"${WORK}/renames") renamed)"
docker volume rm "$data" >/dev/null

# --- 5. --import-status on a fresh volume --------------------------------------------------------------------------
blank="$(volume blank)"
empty="$(volume empty)"
out="$(kit "$blank" "$empty" --network none -- migrate --import-status)" || fail "import-status" "exit $?"
[ "$(head -n 1 <<<"$out")" = "no marker" ] || fail "import-status" "a fresh volume has a marker"
[ -z "$(tool -v "${blank}:/data" -- ls /data)" ] || fail "import-status" "it created files on a fresh volume"
pass "migrate --import-status on a fresh volume prints no marker and creates nothing"

# --- 6. serve imports on its own, sampled across a restart --------------------------------------------------------
# get prints "<status> <body>" of GET $1 from inside the directory's network namespace, which serve shares.
get() {
  local out body
  out="$(docker exec "$DC" curl -s --max-time 5 -w '\n%{http_code}' "$1" 2>/dev/null || true)"
  body="${out%$'\n'*}"
  printf '%s %s' "${out##*$'\n'}" "${body%$'\n'}"
}
until_status() { # url status step seconds
  local _ got
  for _ in $(seq 1 $((${4:-30} * 2))); do
    got="$(get "$1")"
    if [ "${got%% *}" = "$2" ]; then
      BODY="${got#* }"
      return 0
    fi
    sleep 0.5
  done
  fail "$3" "GET $1 never answered $2 within ${4:-30} s (last: ${got})"
}
serve() { # legacy, then docker options: the data volume's mount, any other
  local legacy="$1"
  shift
  if [ -n "$CURRENT" ]; then
    docker logs "$CURRENT" >>"${WORK}/logs" 2>&1 || true
    docker rm -f "$CURRENT" >/dev/null 2>&1 || true
  fi
  CURRENT="${P}-serve-$(random 3)"
  docker run -d --name "$CURRENT" --network "container:${DC}" "${HARDENED[@]}" --memory "$MEMORY" --cpus 1 \
    -v "${legacy}:/legacy:ro" "${IMPORT_ENV[@]}" --env-file "${WORK}/serve.env" "${LDAP[@]}" "$@" "$IMAGE" >/dev/null
}
log_count() { docker logs "$CURRENT" 2>&1 | grep -c "$1" || true; }
# until_swept waits for the sweeper's n-th "sweep" line. The start-up sweep ends in one full PRAGMA
# incremental_vacuum on the store's only writer, and a container stopped during it rolls the vacuum back, so the next
# start repeats it and the worker's first tick (and with it /healthz) waits behind it. A sweep that finds nothing logs
# nothing, so only the serve import's first sweep is waited for: on this source it always expires the fill's messages
# and deletes the fixture's stale rate counters, and once it has committed later starts have nothing to vacuum.
until_swept() { # n step seconds
  local _
  for _ in $(seq 1 "$3"); do
    [ "$(log_count '"msg":"sweep"')" -ge "$1" ] && return 0
    [ "$(log_count '"msg":"sweep failed"')" = 0 ] || fail "$2" "the sweep failed"
    sleep 1
  done
  fail "$2" "no sweep completed within $3 s"
}
served="$(volume serve)"
began=$SECONDS
serve "$legacy" -v "${served}:/data"
sample "$CURRENT"
until_status http://127.0.0.1:9200/healthz 200 "serve import" 900
took=$((SECONDS - began))
until_swept 1 "serve import" 900
[ "$(log_count '"msg":"import complete: marker written"')" = 1 ] || fail "serve import" "not one line: import complete: marker written"
docker restart "$CURRENT" >/dev/null
until_status http://127.0.0.1:9200/healthz 200 "restart"
[ "$(log_count '"msg":"import complete: marker written"')" = 1 ] || fail "restart" "the restart imported again"
[ "$(log_count '"msg":"import refused"')" = 0 ] || fail "restart" "an import was refused"
peak "serve import and restart" 1
pass "serve imports once in ${took} s, with the directory pre-flight, and a restart imports nothing"

# --- 7. The source gone, the marker present ------------------------------------------------------------------------
serve "$empty" -v "${served}:/data"
until_status http://127.0.0.1:9200/healthz 200 "source gone"
[ "$(log_count 'import source is missing; the marker is present, so it is ignored')" = 1 ] ||
  fail "source gone" "no line saying the missing source is ignored"
pass "with the marker present a missing source is ignored and enqueue serves"
docker logs "$CURRENT" >>"${WORK}/logs" 2>&1 || true
docker rm -f "$CURRENT" >/dev/null
CURRENT=""
docker volume rm "$served" >/dev/null

# --- 8. Refusals ---------------------------------------------------------------------------------------------------
refused() {
  local code="$1" got
  until_status http://127.0.0.1:9201/healthz 503 "$code"
  [ "$BODY" = "{\"status\":\"unavailable\",\"reason\":\"${code}\"}" ] || fail "$code" "/healthz answered ${BODY}"
  [ "$(docker inspect --format '{{.State.Running}}' "$CURRENT")" = true ] || fail "$code" "serve exited"
  got="$(get http://127.0.0.1:9200/healthz)"
  [ "${got%% *}" = 000 ] || fail "$code" "enqueue answered ${got%% *}"
  [ "$(log_count "\"msg\":\"import refused\".*\"reason\":\"${code}\"")" = 1 ] || fail "$code" "not one import refused line"
  pass "${code}: serve stays up on /healthz only (503 ${code}), enqueue is off, one log line"
}
missing_data="$(volume missing)"
serve "$empty" -v "${missing_data}:/data"
refused source_missing

small="$(volume small)"
source_in "$small"
unknown="$(volume unknown)"
source_in "$unknown"
tool -v "${unknown}:/data" -- schema-version /data/commsgun.db 3
unknown_data="$(volume unknown-data)"
serve "$unknown" -v "${unknown_data}:/data"
refused source_unknown

serve "$small" --tmpfs /data:size=16m,uid=10001,gid=10001,mode=0700
refused low_disk

changed_data="$(volume changed-data)"
out="$(kit "$changed_data" "$small" --network none -- migrate --import)" || fail "source_changed" "the import of the source exited $?"
tool -v "${small}:/data" -- change /data/commsgun.db
serve "$small" -v "${changed_data}:/data"
refused source_changed
docker logs "$CURRENT" >>"${WORK}/logs" 2>&1 || true
docker rm -f "$CURRENT" >/dev/null
CURRENT=""

if grep -qF -f "${WORK}/secrets" "${WORK}/logs"; then fail "logs hold no secret" "a key, token or password is logged"; fi
pass "logs hold no secret"

echo "import-smoke: ok"
