#!/usr/bin/env bash
# Runs the API and UI images together, hardened as the edge runs them at platform-tenant.yml's memory limits, on the
# fake provider, and asserts commsgun's public contract end to end: the smoke of 8298d23 (scripts/smoke.sh:278-446)
# on the kit images. Tenant-owned. The shared settings are scripts/smoke-contract.sh's.
# Prints PASS and FAIL lines and enumerated outcomes only: never a key, password, token or session, and no recipient
# but the fixed smoke addresses. Needs Linux, bash, curl, openssl, Go and a Docker daemon.
set -euo pipefail

API_IMAGE="${1:?usage: contract-smoke.sh <api-image> <ui-image>}"
UI_IMAGE="${2:?usage: contract-smoke.sh <api-image> <ui-image>}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
CONTRACT="${ROOT}/scripts/smoke-contract.sh"

[ -f "$CONTRACT" ] || { echo "FAIL contract: ${CONTRACT} is missing" >&2; exit 1; }
SMOKE_ENV=()
SMOKE_SERVICES=()
SMOKE_SMTP_ENV=()
# shellcheck source-path=SCRIPTDIR source=smoke-contract.sh
. "$CONTRACT"
for v in SMOKE_GUARDED_METHOD SMOKE_ENQUEUE_METHOD SMOKE_ENQUEUE_APP SMOKE_SMTP_APP SMOKE_SMTP_SENDER \
  SMOKE_SMTP_SERVER_NAME; do
  [ -n "${!v:-}" ] || { echo "FAIL contract: ${v} is empty or unset in ${CONTRACT}" >&2; exit 1; }
done
ENQUEUE_VERB="${SMOKE_ENQUEUE_METHOD%% *}"
ENQUEUE_PATH="${SMOKE_ENQUEUE_METHOD#* }"
case "$ENQUEUE_PATH" in /*) ;; *) echo "FAIL contract: SMOKE_ENQUEUE_METHOD is not METHOD /path" >&2; exit 1 ;; esac
# The tenant's own settings, as -e NAME=value for every run of the API image, and the SMTP binds for serve's; never
# printed.
TENANT_ENV=()
SMTP_ENV=()
for v in "${SMOKE_ENV[@]}" "${SMOKE_SMTP_ENV[@]}"; do
  case "${v%%=*}" in
  "$v" | "" | [!A-Za-z_]* | *[!A-Za-z0-9_]*)
    echo "FAIL contract: SMOKE_ENV or SMOKE_SMTP_ENV in ${CONTRACT} has an entry that is not NAME=value" >&2
    exit 1
    ;;
  esac
done
for v in "${SMOKE_ENV[@]}"; do TENANT_ENV+=(-e "$v"); done
for v in "${SMOKE_SMTP_ENV[@]}"; do SMTP_ENV+=(-e "$v"); done

ENQUEUE_PORT="${CONTRACT_ENQUEUE_PORT:-19200}"
UI_PORT="${CONTRACT_UI_PORT:-19202}"
API_MEMORY="$(cd "$ROOT" && go tool tenantkit manifest mem-limit api)" ||
  { echo "FAIL manifest: services.api.mem_limit could not be read from platform-tenant.yml" >&2; exit 1; }
UI_MEMORY="$(cd "$ROOT" && go tool tenantkit manifest mem-limit ui)" ||
  { echo "FAIL manifest: services.ui.mem_limit could not be read from platform-tenant.yml" >&2; exit 1; }
HARDENED=(--read-only --cap-drop ALL --security-opt no-new-privileges)

random() { head -c "$1" /dev/urandom | od -An -tx1 | tr -d ' \n'; }

SUFFIX="$(random 6)"
API="commsgun-contract-api-${SUFFIX}"
UI="commsgun-contract-ui-${SUFFIX}"
NETWORK="commsgun-contract-${SUFFIX}"
VOLUME="commsgun-contract-${SUFFIX}"
WORK="$(mktemp -d)"
chmod 0700 "$WORK"

cleanup() {
  docker rm -f "$UI" "$API" >/dev/null 2>&1 || true
  docker network rm "$NETWORK" >/dev/null 2>&1 || true
  docker volume rm "$VOLUME" >/dev/null 2>&1 || true
  rm -rf "$WORK"
}
trap cleanup EXIT

ENQUEUE="http://127.0.0.1:${ENQUEUE_PORT}"
UI_URL="http://127.0.0.1:${UI_PORT}"
ORIGIN="http://localhost:${UI_PORT}"
COOKIE_NAME="__Host-commsgun_session"
PERSON="smoke-${SUFFIX}"
RCPT_A="smoke-a@example.com"
RCPT_B="smoke-b@example.com"
RCPT_SMS="+15551234567"
RCPT_PROBE="smoke-probe@example.com"
RCPT_SMTP="smoke-smtp@example.com"
OUTSIDE_SENDER="outside@commsgun.test"
PROBE_KEY="smoke-probe-1"

# Every secret of the run is in $WORK/secrets, one per line, so the logs can be searched for each.
secret() {
  local value
  value="$(random 24)"
  printf '%s\n' "$value" >>"${WORK}/secrets"
  printf '%s' "$value"
}
TOKEN="$(secret)"
PASSWORD="$(secret)"

# serve needs SERVICE_KEYS while api/acl/roles.yaml declares service_classes: a throwaway key of each class, under the
# class's name, and of each service SMOKE_SERVICES names (name:class), as scripts/smoke.sh makes them.
CLASSES="$(cd "$ROOT" && go tool tenantkit roles service-classes)" ||
  { echo "FAIL roles: the service classes could not be read from api/acl/roles.yaml" >&2; exit 1; }
declare -A KEY=() CLASS_OF=()
for class in $CLASSES; do KEY[$class]="$(secret)"; done
for service in "${SMOKE_SERVICES[@]}"; do
  name="${service%%:*}" class="${service#*:}"
  valid=1
  case "$service" in *:*) ;; *) valid="" ;; esac
  case "$name" in "" | [!a-z]* | *[!a-z0-9_.-]*) valid="" ;; esac
  case " ${CLASSES//$'\n'/ } " in *" ${class} "*) ;; *) valid="" ;; esac
  [ -z "${KEY[$name]+set}" ] || valid=""
  if [ -z "$valid" ]; then
    echo "FAIL contract: SMOKE_SERVICES in ${CONTRACT} has an entry that is not name:class of a declared class and a new name" >&2
    exit 1
  fi
  KEY[$name]="$(secret)"
  CLASS_OF[$name]="$class"
done
SERVICE_KEYS=""
for name in "${!KEY[@]}"; do
  class="${CLASS_OF[$name]:-$name}"
  SERVICE_KEYS+="${SERVICE_KEYS:+,}\"${name}\":{\"key\":\"${KEY[$name]}\",\"class\":\"${class}\"}"
done
# App ops (SMOKE_SERVICES) sends the probe and is the contract's one app with an sms channel.
for app in "$SMOKE_ENQUEUE_APP" "$SMOKE_SMTP_APP" ops; do
  [ -n "${KEY[$app]:-}" ] || { echo "FAIL contract: no service key is named ${app}" >&2; exit 1; }
done

# Secrets reach the containers in env files and curl in header files, never on a command line.
old_umask="$(umask)"
umask 077
cat >"${WORK}/api.env" <<EOF
INTERNAL_API_TOKEN=${TOKEN}
AUDIT_KEY=$(secret)
SERVICE_KEYS={${SERVICE_KEYS}}
OIDC_ISSUER=https://sso-${SUFFIX}.invalid
LDAP_URL=ldap://localhost:3890
LDAP_BASE_DN=dc=smoke,dc=invalid
LDAP_BIND_DN=uid=smoke,dc=smoke,dc=invalid
LDAP_BIND_PASSWORD=$(secret)
EOF
cat >"${WORK}/ui.env" <<EOF
INTERNAL_API_TOKEN=${TOKEN}
OIDC_CLIENT_SECRET=$(secret)
SESSION_SEAL_KEY=$(secret)
EOF
for name in "${!KEY[@]}"; do printf 'Authorization: Bearer %s\n' "${KEY[$name]}" >"${WORK}/key-${name}.h"; done
printf 'Authorization: Bearer wrong-%s\n' "${KEY[$SMOKE_ENQUEUE_APP]}" >"${WORK}/key-wrong.h"
umask "$old_umask"

pass() { echo "PASS $1"; }

fail() {
  echo "FAIL $1${2:+: $2}" >&2
  docker logs "$API" >&2 || true
  docker logs "$UI" >&2 || true
  exit 1
}

expect_eq() { # name expected actual
  if [ "$2" = "$3" ]; then pass "$1"; else fail "$1" "expected $2, got $3"; fi
}

port_busy() { (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }

wait_ok() { # name url
  local _
  for _ in $(seq 1 30); do
    if curl -fsS "$2" >/dev/null 2>&1; then
      pass "$1"
      return 0
    fi
    sleep 1
  done
  fail "$1" "no 200 from $2 within 30 s"
}

wait_for() { # name function
  local _
  for _ in $(seq 1 30); do
    if "$2"; then
      pass "$1"
      return 0
    fi
    sleep 1
  done
  fail "$1" "not seen within 30 s"
}

# The UI image reads the client's address from X-Forwarded-For (XFF_DEPTH=1), as behind the edge's Caddy.
ui_curl() { curl -sS -H 'X-Forwarded-For: 203.0.113.9' "$@"; }

enqueue() { # app key-header-file idempotency-key body -> prints "<body>\n<status>"
  curl -sS -w '\n%{http_code}' -X "$ENQUEUE_VERB" "${ENQUEUE}${ENQUEUE_PATH}" \
    -H "X-Commsgun-App: $1" -H @"$2" -H "Idempotency-Key: $3" -H 'Content-Type: application/json' -d "$4"
}

# The cgroup's peak in MiB, rounded up (memory.peak, or v1's memory.max_usage_in_bytes); empty when unreadable.
peak_mib() {
  local pid line path file bytes
  pid="$(docker inspect --format '{{.State.Pid}}' "$1" 2>/dev/null)" || return 0
  [ -r "/proc/${pid}/cgroup" ] || return 0
  while IFS= read -r line; do
    case "$line" in
    0::*) path="/sys/fs/cgroup${line#0::}/memory.peak" ;;
    *:memory:*) path="/sys/fs/cgroup/memory${line#*:memory:}/memory.max_usage_in_bytes" ;;
    *) continue ;;
    esac
    [ -r "$path" ] && file="$path" && break
  done <"/proc/${pid}/cgroup"
  [ -n "${file:-}" ] || return 0
  bytes="$(cat "$file")"
  echo $(((bytes + 1048575) / 1048576))
}

mib() { # a docker memory limit (96m, 1g, 100000k, bytes) -> MiB
  local n="${1%[bkmgBKMG]}"
  case "$1" in
  *[gG]) echo $((n * 1024)) ;;
  *[mM]) echo "$n" ;;
  *[kK]) echo $((n / 1024)) ;;
  *) echo $((n / 1048576)) ;;
  esac
}

for p in "$ENQUEUE_PORT" "$UI_PORT"; do
  if port_busy "$p"; then
    echo "FAIL port $p is busy; set CONTRACT_ENQUEUE_PORT / CONTRACT_UI_PORT" >&2
    exit 1
  fi
done

for image in "$API_IMAGE" "$UI_IMAGE"; do
  user="$(docker inspect --format '{{.Config.User}}' "$image")"
  [ "$user" = "10001:10001" ] || fail "image user" "an image runs as ${user}"
done
pass "both images run as 10001:10001"

# A throwaway CA and STARTTLS pair for SMOKE_SMTP_SERVER_NAME, mounted where the manifest mounts the pair; the key is
# world-readable because the API runs as uid 10001.
TLS_DIR="${WORK}/smtp-tls"
mkdir -m 0755 "$TLS_DIR"
printf 'subjectAltName=DNS:%s\nextendedKeyUsage=serverAuth\n' "$SMOKE_SMTP_SERVER_NAME" >"${WORK}/smtp.ext"
{ openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 1 -subj '/CN=commsgun contract CA' \
  -addext 'basicConstraints=critical,CA:TRUE' -addext 'keyUsage=critical,keyCertSign' \
  -keyout "${WORK}/ca.key" -out "${WORK}/ca.pem" &&
  openssl req -new -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj "/CN=${SMOKE_SMTP_SERVER_NAME}" \
    -keyout "${TLS_DIR}/server.key" -out "${WORK}/smtp.csr" &&
  openssl x509 -req -in "${WORK}/smtp.csr" -CA "${WORK}/ca.pem" -CAkey "${WORK}/ca.key" -set_serial 1 -days 1 \
    -extfile "${WORK}/smtp.ext" -out "${TLS_DIR}/server.crt"; } >/dev/null 2>&1 ||
  { echo "FAIL smtp test certificate: openssl failed" >&2; exit 1; }
chmod 0644 "${TLS_DIR}/server.key" "${TLS_DIR}/server.crt"

# Prints one line of enumerated SMTP outcomes (reply codes, TLS error codes), never an input value.
cat >"${WORK}/smtp-client.mjs" <<'JS'
import net from 'node:net';
import tls from 'node:tls';

const e = process.env;
const out = [];
const done = (code) => {
	process.stdout.write(out.join(' ') + '\n');
	process.exit(code);
};
setTimeout(() => {
	out.push('timeout');
	done(1);
}, 20000);

let sock;
let buf = Buffer.alloc(0);
let pending = null;
const onData = (d) => {
	buf = Buffer.concat([buf, d]);
	pump();
};
function pump() {
	if (!pending) return;
	const text = buf.toString('latin1');
	for (let at = 0; ; ) {
		const nl = text.indexOf('\r\n', at);
		if (nl < 0) return;
		const line = text.slice(at, nl);
		at = nl + 2;
		if (line[3] !== '-') {
			const lines = text.slice(0, at - 2).split('\r\n');
			buf = buf.subarray(at);
			const resolve = pending;
			pending = null;
			resolve({ code: Number(line.slice(0, 3)), lines });
			return;
		}
	}
}
const attach = (s) => {
	sock = s;
	s.on('data', onData);
	s.on('error', () => {
		out.push('conn_error');
		done(1);
	});
};
const reply = () => new Promise((resolve) => ((pending = resolve), pump()));
const cmd = (line) => (sock.write(line + '\r\n'), reply());
const authOffered = (r) => (r.lines.some((l) => /^250[ -]AUTH\b/i.test(l)) ? 'yes' : 'no');

const plain = net.connect(Number(e.SMTP_PORT), e.SMTP_HOST);
attach(plain);
const greeting = await reply();
if (greeting.code !== 220) (out.push(`greeting=${greeting.code}`), done(1));
let ehlo = await cmd('EHLO client.smoke.invalid');

if (e.SMTP_MODE === 'plaintext') {
	out.push(`ehlo_auth=${authOffered(ehlo)}`);
	out.push(`mail=${(await cmd(`MAIL FROM:<${e.SMTP_FROM}>`)).code}`);
	await cmd('QUIT');
	done(0);
}

const starttls = await cmd('STARTTLS');
out.push(`starttls=${starttls.code}`);
if (starttls.code !== 220) done(1);
plain.removeAllListeners('data');
plain.removeAllListeners('error');
const secure = tls.connect({ socket: plain, servername: e.SMTP_SERVERNAME, ca: e.SMTP_CA });
const verify = await new Promise((resolve) => {
	secure.once('secureConnect', () => resolve('ok'));
	secure.once('error', (err) => resolve(err.code || 'error'));
});
out.push(`verify=${verify}`);
if (verify !== 'ok') done(e.SMTP_MODE === 'starttls' ? 0 : 1);
attach(secure);
ehlo = await cmd('EHLO client.smoke.invalid');
if (e.SMTP_MODE === 'starttls') (await cmd('QUIT'), done(0));

out.push(`ehlo_auth=${authOffered(ehlo)}`);
const plainAuth = Buffer.from(`\0${e.SMTP_USER}\0${e.SMTP_KEY}`).toString('base64');
const auth = await cmd(`AUTH PLAIN ${plainAuth}`);
out.push(`auth=${auth.code}`);
const step = async (name, line) => {
	const r = await cmd(line);
	out.push(`${name}=${r.code}`);
	return r.code;
};
if (
	auth.code === 235 &&
	(await step('mail', `MAIL FROM:<${e.SMTP_FROM}>`)) === 250 &&
	(await step('rcpt', `RCPT TO:<${e.SMTP_RCPT}>`)) === 250
) {
	const data = await cmd('DATA');
	if (data.code !== 354) out.push(`data=${data.code}`);
	else {
		const msg = [
			`From: <${e.SMTP_FROM}>`,
			`To: <${e.SMTP_RCPT}>`,
			'Subject: smoke smtp',
			`Message-ID: <${e.SMTP_MSGID}>`,
			`Date: ${new Date().toUTCString()}`,
			'Content-Type: text/plain; charset=us-ascii',
			'',
			'smoke'
		].join('\r\n');
		await step('data', `${msg}\r\n.`);
	}
}
await cmd('QUIT');
done(0);
JS

docker network create "$NETWORK" >/dev/null
docker volume create "$VOLUME" >/dev/null

# The UI as ui-smoke.sh runs it, with the API on the smoke network; it starts first.
docker run -d --name "$UI" --network "$NETWORK" "${HARDENED[@]}" --memory "$UI_MEMORY" \
  -p "127.0.0.1:${UI_PORT}:9202" --env-file "${WORK}/ui.env" \
  -e API_BASE_URL="http://${API}:9201" -e ORIGIN="$ORIGIN" \
  -e OIDC_ISSUER="https://sso-${SUFFIX}.invalid" -e OIDC_CLIENT_ID=smoke \
  "$UI_IMAGE" >/dev/null
wait_ok "ui healthz" "${UI_URL}/healthz"
# Until the API answers, the UI's API health is not 200.
healthz_start=$SECONDS
while [ $((SECONDS - healthz_start)) -le 3 ]; do
  code="$(curl -sS -o /dev/null -w '%{http_code}' --max-time 1 "${UI_URL}/healthz/api" 2>/dev/null || true)"
  [ "$code" != 200 ] || fail "ui api health waits for the api" "/healthz/api answered 200 before the api ran"
  sleep 0.5
done
pass "ui api health waits for the api"

# The API as the edge runs it, with an unreachable directory serve starts with (no sign-in here reaches it), and only
# the enqueue listener published; the UI reaches 9201 and the SMTP client 9203 on the smoke network.
docker run -d --name "$API" --network "$NETWORK" "${HARDENED[@]}" --memory "$API_MEMORY" \
  -v "${VOLUME}:/data" -v "${TLS_DIR}:/smtp-tls:ro" -p "127.0.0.1:${ENQUEUE_PORT}:9200" \
  --env-file "${WORK}/api.env" "${TENANT_ENV[@]}" "${SMTP_ENV[@]}" "$API_IMAGE" >/dev/null

wait_ok "api healthz" "${ENQUEUE}/healthz"
wait_ok "ui reaches the api" "${UI_URL}/healthz/api"

email_body='{"channel":"email","to":["'"$RCPT_A"'","'"$RCPT_B"'"],"subject":"smoke","text":"smoke"}'
APP_KEY="${WORK}/key-${SMOKE_ENQUEUE_APP}.h"
out="$(enqueue "$SMOKE_ENQUEUE_APP" "$APP_KEY" smoke-1 "$email_body" || true)"
expect_eq "enqueue email 202" 202 "${out##*$'\n'}"
out="$(enqueue "$SMOKE_ENQUEUE_APP" "$APP_KEY" smoke-1 "$email_body" || true)"
expect_eq "idempotent repeat 200" 200 "${out##*$'\n'}"
case "$out" in
*'"duplicate":true'*) pass "idempotent repeat is a duplicate" ;;
*) fail "idempotent repeat is a duplicate" "body lacks \"duplicate\":true" ;;
esac
out="$(enqueue "$SMOKE_ENQUEUE_APP" "${WORK}/key-wrong.h" smoke-2 "$email_body" || true)"
expect_eq "wrong key 401" 401 "${out##*$'\n'}"
# App ops is the contract's app with an sms channel; no sms provider, so the message is held.
out="$(enqueue ops "${WORK}/key-ops.h" smoke-3 '{"channel":"sms","to":["'"$RCPT_SMS"'"],"body":"smoke"}' || true)"
expect_eq "enqueue sms 202" 202 "${out##*$'\n'}"

code="$(ui_curl -o /dev/null -w '%{http_code}' "${UI_URL}/" || true)"
expect_eq "ui unauthenticated GET / is 303" 303 "$code"
location="$(ui_curl -o /dev/null -w '%{redirect_url}' "${UI_URL}/" || true)"
case "$location" in
*/login*) pass "ui redirects to /login" ;;
*) fail "ui redirects to /login" "Location was ${location}" ;;
esac

not_found() { # path [method] -> "<status> <body>"
  local status
  status="$(curl -sS -o "${WORK}/nf.out" -w '%{http_code}' -X "${2:-GET}" -H 'Content-Type: application/json' -d '{}' \
    "${ENQUEUE}$1" || true)"
  printf '%s %s' "$status" "$(tr -d '\n' <"${WORK}/nf.out")"
}
expect_eq "admin API not on enqueue port" '404 {"error":"not_found"}' "$(not_found /admin/v1/stats)"
expect_eq "admin RPCs not on enqueue port" '404 {"error":"not_found"}' "$(not_found "/${SMOKE_GUARDED_METHOD}" POST)"
expect_eq "session RPCs not on enqueue port" '404 {"error":"not_found"}' \
  "$(not_found /tenantkit.identity.v1.SessionService/SignIn POST)"

# The admin CLI, as the manifest's admin service runs it; its output (audit lines, a refusal) is printed only when it
# fails.
admin() {
  local out
  out="$(docker run -i --rm --network none "${HARDENED[@]}" --memory "$API_MEMORY" -v "${VOLUME}:/data" \
    "${TENANT_ENV[@]}" "$API_IMAGE" admin "$@" 2>&1)" && return 0
  printf '%s\n' "$out" >&2
  return 1
}
printf '%s\n' "$PASSWORD" | admin create "$PERSON" --role admin || fail "cli create admin" "refused"
pass "cli create admin exits 0"

printf '%s' "$PASSWORD" | ui_curl -D "${WORK}/login.headers" -o /dev/null -X POST "${UI_URL}/login" \
  -H "Origin: ${ORIGIN}" --data-urlencode "username=${PERSON}" --data-urlencode 'password@-' || true
SESSION="$({ grep -i "^set-cookie: ${COOKIE_NAME}=" "${WORK}/login.headers" |
  sed -E 's/^[^=]*=([^;]*).*/\1/' | tr -d '\r'; } || true)"
[ -n "$SESSION" ] || fail "ui login" "no ${COOKIE_NAME} cookie in the response"
printf '%s\n' "$SESSION" >>"${WORK}/secrets"
(umask 077 && printf 'Cookie: %s=%s\n' "$COOKIE_NAME" "$SESSION" >"${WORK}/cookie.h")
pass "ui login"

ui_page() { ui_curl -H @"${WORK}/cookie.h" "${UI_URL}$1"; }

rows() { { grep -o 'data-testid="message"' || true; } | wc -l | tr -d ' '; }

sent_page_lists_both() {
  local page
  page="$(ui_page '/messages?state=sent' || true)"
  case "$page" in
  *"$RCPT_A"*"$RCPT_B"* | *"$RCPT_B"*"$RCPT_A"*) return 0 ;;
  *) return 1 ;;
  esac
}

# The overview's provider usage: the sms channel has no provider and holds the one sms.
overview_shows_held() {
  case "$(ui_page / 2>/dev/null | sed 's/<!--[^>]*-->//g' || true)" in *'No provider · 1 held'*) return 0 ;; *) return 1 ;; esac
}

wait_for "ui lists both recipients as sent" sent_page_lists_both
wait_for "ui overview shows the held sms" overview_shows_held

# The probe is the dashboard's form action: the form's fields, the provider the person saw and a fixed key, so a
# repeat must not send again. As a browser without JavaScript posts it; prints the status, the page is in $WORK/probe.html.
probe() { # origin
  ui_curl -o "${WORK}/probe.html" -w '%{http_code}' -X POST "${UI_URL}/probe" -H @"${WORK}/cookie.h" -H "Origin: $1" \
    -H 'Accept: text/html' --data-urlencode channel=email --data-urlencode "to=${RCPT_PROBE}" --data-urlencode "idempotency-key=${PROBE_KEY}" \
    --data-urlencode provider_email=fake || true
}

ops_sent() { ui_page '/messages?state=sent&app=ops' || true; }

probe_is_sent() { case "$(ops_sent)" in *"$RCPT_PROBE"*) return 0 ;; *) return 1 ;; esac; }

code="$(probe 'https://evil.example')"
expect_eq "probe from another origin is 403" 403 "$code"
[ "$(ops_sent | rows)" = 0 ] || fail "probe from another origin sends nothing" "app ops has a sent message"
pass "probe from another origin sends nothing"
first=""
for attempt in first repeated; do
  code="$(probe "$ORIGIN")"
  expect_eq "${attempt} probe answers 200" 200 "$code"
  page="$(sed 's/<!--[^>]*-->//g' "${WORK}/probe.html")"
  case "$page" in
  *'Probe queued.'*) pass "${attempt} probe is queued" ;;
  *) fail "${attempt} probe is queued" "the page does not say Probe queued." ;;
  esac
  id="$({ grep -o 'href="/messages/[^"?]*"' <<<"$page" || true; } | sed -n 1p)"
  [ -n "$id" ] || fail "${attempt} probe links its message" "no message link"
  if [ -z "$first" ]; then first="$id"; fi
done
same_probe=different
if [ "$id" = "$first" ]; then same_probe=same; fi
expect_eq "repeated probe is the same probe" same "$same_probe"
wait_for "ui lists the probe as sent by app ops" probe_is_sent
expect_eq "the probe sent one message" 1 "$(ops_sent | rows)"

# The SMTP port is never published: the client runs in the UI image on the smoke network.
smtp() { # mode servername app key-name mail-from -> prints the client's outcome line
  local key="${KEY[$4]:-wrong-${KEY[$SMOKE_SMTP_APP]}}"
  (umask 077 && printf 'SMTP_KEY=%s\n' "$key" >"${WORK}/smtp.env")
  docker run --rm -i --network "$NETWORK" "${HARDENED[@]}" --env-file "${WORK}/smtp.env" \
    -e SMTP_HOST="$API" -e SMTP_PORT=9203 -e SMTP_MODE="$1" -e SMTP_SERVERNAME="$2" -e SMTP_CA="$(cat "${WORK}/ca.pem")" \
    -e SMTP_USER="$3" -e SMTP_FROM="$5" -e SMTP_RCPT="$RCPT_SMTP" -e SMTP_MSGID="smoke-${SUFFIX}@${SMOKE_SMTP_SERVER_NAME}" \
    "$UI_IMAGE" node --input-type=module - <"${WORK}/smtp-client.mjs"
}

S="$SMOKE_SMTP_APP"
out="$(smtp plaintext "$SMOKE_SMTP_SERVER_NAME" "$S" "$S" "$SMOKE_SMTP_SENDER" || true)"
expect_eq "smtp before STARTTLS offers no AUTH and refuses MAIL" "ehlo_auth=no mail=530" "$out"
out="$(smtp starttls "$SMOKE_SMTP_SERVER_NAME" "$S" "$S" "$SMOKE_SMTP_SENDER" || true)"
expect_eq "smtp STARTTLS verifies for ${SMOKE_SMTP_SERVER_NAME}" "starttls=220 verify=ok" "$out"
out="$(smtp starttls other.smoke.invalid "$S" "$S" "$SMOKE_SMTP_SENDER" || true)"
expect_eq "smtp STARTTLS fails verification for another name" \
  "starttls=220 verify=ERR_TLS_CERT_ALTNAME_INVALID" "$out"
out="$(smtp submit "$SMOKE_SMTP_SERVER_NAME" "$S" "$S" "$SMOKE_SMTP_SENDER" || true)"
expect_eq "smtp submission is queued" \
  "starttls=220 verify=ok ehlo_auth=yes auth=235 mail=250 rcpt=250 data=250" "$out"

smtp_message_listed() { case "$(ui_page "/messages?app=${S}" || true)" in *"$RCPT_SMTP"*) return 0 ;; *) return 1 ;; esac; }
wait_for "ui lists the smtp message for app ${S}" smtp_message_listed

out="$(smtp submit "$SMOKE_SMTP_SERVER_NAME" "$S" wrong "$SMOKE_SMTP_SENDER" || true)"
expect_eq "smtp wrong key is refused" "starttls=220 verify=ok ehlo_auth=yes auth=535" "$out"
out="$(smtp submit "$SMOKE_SMTP_SERVER_NAME" "$S" "$S" "$OUTSIDE_SENDER" || true)"
expect_eq "smtp sender outside the app's senders is refused" \
  "starttls=220 verify=ok ehlo_auth=yes auth=235 mail=550" "$out"
out="$(smtp submit "$SMOKE_SMTP_SERVER_NAME" "$SMOKE_ENQUEUE_APP" "$SMOKE_ENQUEUE_APP" "$SMOKE_SMTP_SENDER" || true)"
expect_eq "smtp refuses a key of class app" "starttls=220 verify=ok ehlo_auth=yes auth=535" "$out"
out="$(enqueue "$S" "${WORK}/key-${S}.h" smoke-smtp-http "$email_body" || true)"
expect_eq "enqueue refuses the smtp-class key 401" 401 "${out##*$'\n'}"

# A restart starts a fresh cgroup, so the ceiling applies to the larger of the peaks before and after it.
api_peak_before="$(peak_mib "$API")"
ui_peak_before="$(peak_mib "$UI")"

docker restart "$API" >/dev/null
wait_ok "api healthz after restart" "${ENQUEUE}/healthz"
wait_for "sent messages persisted across api restart" sent_page_lists_both

for c in "$API" "$UI"; do
  role="${c#commsgun-contract-}"
  expect_eq "read-only rootfs ${role%%-*}" true "$(docker inspect --format '{{.HostConfig.ReadonlyRootfs}}' "$c" || true)"
done
expect_eq "api user" 10001:10001 "$(docker inspect --format '{{.Config.User}}' "$API" || true)"
expect_eq "ui uid" 10001 "$(docker exec "$UI" node -e 'process.stdout.write(String(process.getuid()))' || true)"

memory() { # name container limit before
  local after peak limit
  after="$(peak_mib "$2")"
  if [ -z "$4" ] || [ -z "$after" ]; then
    fail "$1 memory" "the cgroup's memory peak could not be read"
  fi
  peak=$(($4 > after ? $4 : after))
  limit="$(mib "$3")"
  [ "$(docker inspect --format '{{.State.OOMKilled}}' "$2")" = false ] || fail "$1 memory" "OOM-killed"
  if [ "$peak" -lt "$limit" ]; then pass "$1 memory peak ${peak} MiB within ${3}"; else fail "$1 memory" "peak ${peak} MiB, limit ${3}"; fi
}
memory api "$API" "$API_MEMORY" "$api_peak_before"
memory ui "$UI" "$UI_MEMORY" "$ui_peak_before"

# The break-glass CLI shares the volume and uid, with no network; a disabled user's session ends at once. The kit
# refuses to disable the last user who manages users, so a second administrator keeps that.
secret >/dev/null
tail -n 1 "${WORK}/secrets" | admin create "keeper-${SUFFIX}" --role admin || fail "cli create a second admin" "refused"
admin disable "$PERSON" || fail "cli disable admin" "refused"
pass "cli disable admin exits 0"
code="$(ui_curl -H @"${WORK}/cookie.h" -o /dev/null -w '%{http_code} %{redirect_url}' "${UI_URL}/" || true)"
case "$code" in
"303 "*/login*) pass "disabling a user ends their session" ;;
*) fail "disabling a user ends their session" "got ${code}" ;;
esac

logs="$(docker logs "$API" 2>&1; docker logs "$UI" 2>&1)"
if grep -qF -f "${WORK}/secrets" <<<"$logs"; then fail "logs hold no secret" "a key, token, password or session is logged"; fi
pass "logs hold no secret"

echo "contract smoke: ok"
