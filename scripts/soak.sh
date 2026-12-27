#!/usr/bin/env bash
# The rehearsal's soak (migration spec §7.3; Phase 5b Task 11): an imported clone serves with its tasks, hardened, at
# 128m and one CPU (decision 25), with --network none, every listener bound to all interfaces, SMTP on, and every
# secret a dummy; a load client (tools/soak) on --network container: plays the committed mix (tools/soak/mix.txt)
# through dummy service keys and synthetic users, while scripts/mem-sampler.sh samples the API's anon + swap. Passes
# when the client saw no error and an expected answer in every class, the API never stopped or restarted, and its peak
# stays under 75% of 128m. Tenant-owned. Needs Linux, bash 5, openssl and a Docker daemon, and Go or the golang image.
#
#   soak.sh <api-image> <duration> [<data-volume>]
#
# With <data-volume> (the runbook's rehearsal, on the host, 30m): the throwaway volume the rehearsal imported the
# legacy clone into, which must hold the import's marker; SOAK_SETTINGS names a file of the API's non-secret settings
# as the manifest renders them, COMMSGUN_CONFIG=<one line of JSON> and OIDC_ISSUER=<url>. Without (CI): a throwaway
# volume imported, with --network none, from the committed fixtures (testdata/legacy), served with
# testdata/rehearsal/config.json (the fixtures' four apps, the fake provider).
# The soak creates its synthetic users in that volume (the admin CLI's create-external), so the volume is throwaway.
# SOAK_RATE (requests a second, default 4) and SOAK_USERS (synthetic users, default 2) tune it.
# Nothing in it can reach a provider, a device or a person: the API and the client share one network namespace with no
# interface but loopback. It prints PASS and FAIL lines, the client's counts by class, and the sampler's summary:
# never a key, token, session, username or address.
set -euo pipefail

IMAGE="${1:?usage: soak.sh <api-image> <duration> [<data-volume>]}"
DURATION="${2:?usage: soak.sh <api-image> <duration> [<data-volume>]}"
DATA="${3:-}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SAMPLER="${ROOT}/scripts/mem-sampler.sh"
RATE="${SOAK_RATE:-4}"
USERS="${SOAK_USERS:-2}"
SMTP_NAME=smtp.soak.invalid
LIMIT=$((128 * 1024 * 1024))
MEMORY=128m
HARDENED=(--read-only --cap-drop ALL --security-opt no-new-privileges --user 10001:10001)

case "$DURATION" in *[0-9][smh]) ;; *) echo "FAIL duration: give a Go duration such as 2m or 30m" >&2; exit 1 ;; esac
case "$USERS" in "" | *[!0-9]* | 0) echo "FAIL SOAK_USERS must be a positive number" >&2; exit 1 ;; esac

random() { head -c "$1" /dev/urandom | od -An -tx1 | tr -d ' \n'; }
P="commsgun-soak-$(random 6)"
API="${P}-api"
WORK="$(mktemp -d)"
chmod 0700 "$WORK"
SAMPLING=""

cleanup() {
  [ -z "$SAMPLING" ] || kill "$SAMPLING" 2>/dev/null || true
  docker ps -aq --filter "name=^${P}" | xargs -r docker rm -f >/dev/null 2>&1 || true
  docker volume ls -q --filter "name=^${P}-" | xargs -r docker volume rm >/dev/null 2>&1 || true
  rm -rf "$WORK"
}
trap cleanup EXIT

pass() { echo "PASS $1"; }

fail() {
  echo "FAIL $1${2:+: $2}" >&2
  # The API's log holds codes and counts only.
  docker logs "$API" >&2 2>/dev/null || true
  exit 1
}

secret() {
  local value
  value="$(random 24)"
  printf '%s\n' "$value" >>"${WORK}/secrets"
  printf '%s' "$value"
}

# api runs the API image's command, hardened at 128m and one CPU, without network, over the data volume.
api() { docker run --rm --network none "${HARDENED[@]}" --memory "$MEMORY" --cpus 1 -v "${DATA}:/data" "$@" 2>&1; }

[ "$(docker inspect --format '{{.Config.User}}' "$IMAGE")" = 10001:10001 ] || fail "image user" "not 10001:10001"

# --- The load client: standard library only, so it builds with no network -----------------------------------------
mkdir -m 0755 "${WORK}/bin" "${WORK}/client"
if command -v go >/dev/null 2>&1; then
  (cd "$ROOT" && CGO_ENABLED=0 go build -trimpath -o "${WORK}/bin/soak" ./tools/soak) || fail "tools/soak" "does not build"
else
  # The API's own build image (api/Dockerfile), with no network.
  golang="$(sed -n 's/^FROM \(golang:[^ ]*\) AS build$/\1/p' "${ROOT}/api/Dockerfile")"
  [ -n "$golang" ] || fail "tools/soak" "no golang build image in api/Dockerfile"
  docker run --rm --network none --user "$(id -u):$(id -g)" -e GOTOOLCHAIN=local -e CGO_ENABLED=0 -e GOCACHE=/tmp/cache \
    -e GOPATH=/tmp/go -v "${ROOT}:/src:ro" -v "${WORK}/bin:/out" -w /src "$golang" \
    go build -trimpath -buildvcs=false -o /out/soak ./tools/soak || fail "tools/soak" "does not build"
fi
pass "the load client builds"

# --- The settings, every secret a dummy ---------------------------------------------------------------------------
if [ -n "$DATA" ]; then
  if [ -z "${SOAK_SETTINGS:-}" ] || [ ! -f "$SOAK_SETTINGS" ]; then
    fail "settings" "SOAK_SETTINGS must name the API's settings file"
  fi
  CONFIG_JSON="$(sed -n 's/^COMMSGUN_CONFIG=//p' "$SOAK_SETTINGS")"
  ISSUER="$(sed -n 's/^OIDC_ISSUER=//p' "$SOAK_SETTINGS")"
  ALLOW_FAKE=()
else
  CONFIG_JSON="$(tr -d '\n' <"${ROOT}/testdata/rehearsal/config.json")"
  # The fixtures' identities' issuer (testdata/legacy/README.md), which the import holds them to.
  ISSUER=https://auth.legacy.example
  ALLOW_FAKE=(COMMSGUN_ALLOW_FAKE=1)
fi
if [ -z "$CONFIG_JSON" ] || [ -z "$ISSUER" ]; then fail "settings" "COMMSGUN_CONFIG and OIDC_ISSUER are required"; fi
KEYS="$(COMMSGUN_CONFIG="$CONFIG_JSON" "${WORK}/bin/soak" service-keys)" || fail "service keys" "none made"
grep -o '"key":"[0-9a-f]*"' <<<"$KEYS" | cut -d'"' -f4 >>"${WORK}/secrets"
TOKEN="$(secret)"
(
  umask 077
  printf '%s\n' "INTERNAL_API_TOKEN=${TOKEN}" "AUDIT_KEY=$(secret)" "SERVICE_KEYS=${KEYS}" "RESEND_API_KEY=re_$(secret)" \
    "CREDENTIALS_KEY=$(secret)" "LDAP_BIND_PASSWORD=$(secret)" >"${WORK}/secrets.env"
  printf '%s\n' "INTERNAL_API_TOKEN=${TOKEN}" "SERVICE_KEYS=${KEYS}" "COMMSGUN_CONFIG=${CONFIG_JSON}" \
    "OIDC_ISSUER=${ISSUER}" >"${WORK}/client.env"
)
# The listeners on all interfaces, SMTP on with the dummy pair, and a directory that cannot answer (no network): its
# bind password is a dummy and its CA file a readable PEM.
printf '%s\n' "COMMSGUN_CONFIG=${CONFIG_JSON}" "OIDC_ISSUER=${ISSUER}" "${ALLOW_FAKE[@]}" ENQUEUE_ADDR=0.0.0.0:9200 \
  ADMIN_ADDR=0.0.0.0:9201 SMTP_ADDR=0.0.0.0:9203 SMTP_TLS_CERT_FILE=/smtp-tls/server.crt \
  SMTP_TLS_KEY_FILE=/smtp-tls/server.key LDAP_URL=ldaps://localhost:6360 LDAP_BASE_DN=dc=soak,dc=invalid \
  LDAP_BIND_DN=uid=svc-commsgun,ou=people,dc=soak,dc=invalid LDAP_CA_FILE=/smtp-tls/ca.pem >"${WORK}/settings.env"

# A throwaway CA and STARTTLS pair; the key is world-readable because the API runs as uid 10001.
TLS="${WORK}/tls"
mkdir -m 0755 "$TLS"
printf 'subjectAltName=DNS:%s\nextendedKeyUsage=serverAuth\n' "$SMTP_NAME" >"${WORK}/smtp.ext"
{ openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 1 -subj '/CN=commsgun soak CA' \
  -addext 'basicConstraints=critical,CA:TRUE' -addext 'keyUsage=critical,keyCertSign' \
  -keyout "${WORK}/ca.key" -out "${TLS}/ca.pem" &&
  openssl req -new -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj "/CN=${SMTP_NAME}" \
    -keyout "${TLS}/server.key" -out "${WORK}/smtp.csr" &&
  openssl x509 -req -in "${WORK}/smtp.csr" -CA "${TLS}/ca.pem" -CAkey "${WORK}/ca.key" -set_serial 1 -days 1 \
    -extfile "${WORK}/smtp.ext" -out "${TLS}/server.crt"; } >/dev/null 2>&1 || fail "tls" "openssl failed"
chmod 0644 "${TLS}/server.key" "${TLS}/server.crt" "${TLS}/ca.pem"
cp "${TLS}/ca.pem" "${WORK}/client/ca.pem"
cp "${ROOT}/tools/soak/mix.txt" "${WORK}/client/mix.txt"

# --- The imported clone ---------------------------------------------------------------------------------------------
if [ -z "$DATA" ]; then
  (cd "$ROOT" && CGO_ENABLED=0 go build -trimpath -o "${WORK}/bin/legacy-source" ./api/tools/legacy-source) ||
    fail "legacy-source" "does not build"
  DATA="${P}-data"
  legacy="${P}-legacy"
  for v in "$DATA" "$legacy"; do
    docker volume create "$v" >/dev/null
    # Mounted first where the image has /data, which Docker copies in with its owner, 10001.
    docker run --rm --network none "${HARDENED[@]}" -v "${WORK}/bin:/bin-soak:ro" -v "${v}:/data" \
      --entrypoint /bin-soak/legacy-source "$IMAGE" ls /data >/dev/null
  done
  docker run --rm --network none "${HARDENED[@]}" --tmpfs /tmp:size=64m --entrypoint /bin-soak/legacy-source \
    -v "${WORK}/bin:/bin-soak:ro" -v "${ROOT}/testdata/legacy:/fixtures:ro" -v "${legacy}:/data" "$IMAGE" combine \
    /fixtures/commsgun-v2-messages.db /fixtures/commsgun-v2-users.db /data/commsgun.db
  out="$(api -v "${legacy}:/legacy:ro" -e IMPORT_FROM=/legacy -e IMPORT_FILE=commsgun.db -e "OIDC_ISSUER=${ISSUER}" \
    "$IMAGE" migrate --import)" || fail "import" "migrate --import of the fixtures exited $?"
  grep -qx "problems: 0" <<<"$out" || fail "import" "problems found"
  pass "the fixtures are imported into a throwaway volume with --network none"
fi
out="$(api "$IMAGE" migrate --import-status)" || fail "import-status" "exit $?"
[ "$(head -n 1 <<<"$out")" = "marker present" ] || fail "import-status" "the data volume holds no import marker"
pass "the data volume holds the import's marker"

# Synthetic users of each role the mix names, created in the clone with the admin CLI's create-external; they hold the
# role through the groups CreateOIDCSession asserts.
roles="$(awk '!/^#/ && $3 ~ /^role:/ { sub(/^role:/, "", $3); print $3 }' "${WORK}/client/mix.txt" | sort -u)"
[ -n "$roles" ] || fail "synthetic users" "the mix names no role"
: >"${WORK}/client/users"
for role in $roles; do
  for n in $(seq 1 "$USERS"); do
    name="soak-$(random 4)-${n}"
    subject="$(random 16)"
    api "$IMAGE" admin create-external "$name" --issuer "$ISSUER" --subject "$subject" >/dev/null ||
      fail "synthetic users" "create-external refused"
    echo "${role} ${name} ${subject}" >>"${WORK}/client/users"
  done
done
chmod 0644 "${WORK}/client/"*
pass "${USERS} synthetic users of each role the mix names ($(paste -sd' ' - <<<"$roles")) created with create-external"

# --- Serve, sample, play the mix ------------------------------------------------------------------------------------
docker run -d --name "$API" --network none "${HARDENED[@]}" --memory "$MEMORY" --cpus 1 -v "${DATA}:/data" \
  -v "${TLS}:/smtp-tls:ro" --env-file "${WORK}/secrets.env" --env-file "${WORK}/settings.env" "$IMAGE" >/dev/null
"$SAMPLER" --interval 0.25 "$API" >"${WORK}/sampler.out" &
SAMPLING=$!
began=$SECONDS
set +e
docker run --rm --name "${P}-client" --network "container:${API}" "${HARDENED[@]}" --memory 64m \
  --env-file "${WORK}/client.env" -v "${WORK}/bin/soak:/soak:ro" -v "${WORK}/client:/client:ro" --entrypoint /soak \
  "$IMAGE" -mix /client/mix.txt -users /client/users -smtp-ca /client/ca.pem -smtp-name "$SMTP_NAME" \
  -duration "$DURATION" -rate "$RATE"
rc=$?
set -e
took=$((SECONDS - began))
kill -TERM "$SAMPLING" 2>/dev/null || true
wait "$SAMPLING" || true
SAMPLING=""
line="$(cat "${WORK}/sampler.out")"
echo "$line"
[ "$rc" = 0 ] || fail "load client" "exit ${rc} after ${took} s"
pass "the load client played the mix for ${DURATION} with no error and an expected answer in every class"

[ "$(docker inspect --format '{{.State.Running}} {{.RestartCount}} {{.State.OOMKilled}}' "$API")" = "true 0 false" ] ||
  fail "api" "the API stopped, restarted or was OOM-killed"
bytes="$(sed -n 's/.* peak_bytes=\([0-9]*\) .*/\1/p' <<<"$line")"
samples="$(sed -n 's/.* samples=\([0-9]*\) .*/\1/p' <<<"$line")"
for k in restarts recreates oom_kills gaps; do
  [ "$(sed -n "s/.* ${k}=\([0-9]*\).*/\1/p" <<<"$line")" = 0 ] || fail "memory" "the sampler counted ${k}"
done
[ "${samples:-0}" -ge 20 ] || fail "memory" "only ${samples:-0} samples"
echo "soak peak memory (anon + swap): $((bytes / 1048576)) MiB, $((bytes * 100 / LIMIT))% of ${MEMORY}" \
  "($((bytes * 100 / (96 * 1048576)))% of the manifest's 96m)"
[ "$((bytes * 4))" -le "$((LIMIT * 3))" ] || fail "memory" "peak ${bytes} bytes, over 75% of ${MEMORY}"
pass "the API serves throughout, peaking under 75% of ${MEMORY}"

docker logs "$API" >"${WORK}/api.log" 2>&1
if grep -qF -f "${WORK}/secrets" "${WORK}/api.log"; then fail "logs hold no secret" "a key, token or password is logged"; fi
pass "logs hold no secret"
echo "soak: ok"
