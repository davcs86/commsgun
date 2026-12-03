#!/usr/bin/env bash
# Runs both images together on the fake provider and asserts the public contract end to end.
set -euo pipefail

API_IMAGE="${1:?usage: smoke.sh <api-image> <ui-image>}"
UI_IMAGE="${2:?usage: smoke.sh <api-image> <ui-image>}"

API_MEM_LIMIT_MIB=60
UI_MEM_LIMIT_MIB=140
ENQUEUE_PORT="${SMOKE_ENQUEUE_PORT:-9200}"
UI_PORT="${SMOKE_UI_PORT:-9202}"

SUFFIX="$(head -c 6 /dev/urandom | od -An -tx1 | tr -d ' \n')"
API="commsgun-smoke-api-${SUFFIX}"
UI="commsgun-smoke-ui-${SUFFIX}"
NETWORK="commsgun-smoke-${SUFFIX}"
VOLUME="commsgun-smoke-${SUFFIX}"
WORK="$(mktemp -d)"

APP_KEY="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"
OPS_KEY="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"
ADMIN_API_TOKEN="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"
SESSION_SECRET="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"
ADMIN_PASSWORD="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"
SMTP_KEY="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"

ENQUEUE="http://127.0.0.1:${ENQUEUE_PORT}"
UI_URL="http://127.0.0.1:${UI_PORT}"
ORIGIN="http://localhost:${UI_PORT}"
FORWARDED_HOST="localhost:${UI_PORT}"

RCPT_A="smoke-a@example.com"
RCPT_B="smoke-b@example.com"
RCPT_PROBE="smoke-probe@example.com"
SENDER="Smoke <smoke@example.com>"
OPS_SENDER="Ops <ops@example.com>"
SMTP_SENDER_ADDR="mailer@example.com"
SMTP_SENDER="Mailer <${SMTP_SENDER_ADDR}>"
RCPT_SMTP="smoke-smtp@example.com"
OUTSIDE_SENDER_ADDR="smoke@example.com"
SMTP_NAME="smtp.smoke.invalid"

CONFIG='{"apps":[{"id":"smoke","key":"'"$APP_KEY"'","channels":{
  "email":{"per_minute":10,"per_day":80,"senders":["'"$SENDER"'"],"default_sender":"'"$SENDER"'"},
  "sms":{"per_minute":5,"per_day":50}}},
 {"id":"ops","key":"'"$OPS_KEY"'","channels":{
  "email":{"per_minute":2,"per_day":5,"senders":["'"$OPS_SENDER"'"],"default_sender":"'"$OPS_SENDER"'"}}},
 {"id":"mailer","key":"'"$SMTP_KEY"'","smtp_submission":true,"channels":{
  "email":{"per_minute":5,"per_day":20,"senders":["'"$SMTP_SENDER"'"],"default_sender":"'"$SMTP_SENDER"'"}}}],
 "providers":{"email":{"name":"fake","per_minute":60,"per_day":100},"sms":null}}'

cleanup() {
  docker rm -f "$UI" "$API" >/dev/null 2>&1 || true
  docker network rm "$NETWORK" >/dev/null 2>&1 || true
  docker volume rm "$VOLUME" >/dev/null 2>&1 || true
  rm -rf "$WORK"
}
trap cleanup EXIT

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

port_busy() {
  (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null
}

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

# Requests to the UI must carry the proxy headers the server derives its origin from.
ui_curl() {
  curl -sS -H 'X-Forwarded-Proto: http' -H "X-Forwarded-Host: ${FORWARDED_HOST}" \
    -H 'X-Forwarded-For: 203.0.113.9' "$@"
}

enqueue() { # idempotency-key key body -> prints "<body>\n<status>"
  curl -sS -w '\n%{http_code}' -X POST "$ENQUEUE/v1/messages" \
    -H 'X-Commsgun-App: smoke' -H "Authorization: Bearer $2" \
    -H "Idempotency-Key: $1" -H 'Content-Type: application/json' -d "$3"
}

mem_mib() { # container -> resident MiB (integer, rounded up; 99999 when unreadable)
  { docker stats --no-stream --format '{{.MemUsage}}' "$1" || echo '? ?'; } | awk '{
    v = $1; u = v; sub(/[0-9.]+/, "", u); sub(/[A-Za-z]+$/, "", v)
    if (u == "B") v /= 1048576; else if (u == "KiB") v /= 1024
    else if (u == "GiB") v *= 1024; else if (u != "MiB") v = 99999
    printf "%d\n", (v == int(v)) ? v : int(v) + 1 }'
}

for p in "$ENQUEUE_PORT" "$UI_PORT"; do
  if port_busy "$p"; then
    echo "FAIL port $p is busy; set SMOKE_ENQUEUE_PORT / SMOKE_UI_PORT" >&2
    exit 1
  fi
done

# Throwaway CA and STARTTLS pair; the key is world-readable because the API runs as uid 10001.
TLS_DIR="$WORK/tls"
mkdir -m 0755 "$TLS_DIR"
printf 'subjectAltName=DNS:%s\nextendedKeyUsage=serverAuth\n' "$SMTP_NAME" >"$WORK/smtp.ext"
{ openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 1 -subj '/CN=commsgun smoke CA' \
    -addext 'basicConstraints=critical,CA:TRUE' -addext 'keyUsage=critical,keyCertSign' \
    -keyout "$WORK/ca.key" -out "$WORK/ca.pem" &&
  openssl req -new -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj "/CN=${SMTP_NAME}" \
    -keyout "$TLS_DIR/key.pem" -out "$WORK/smtp.csr" &&
  openssl x509 -req -in "$WORK/smtp.csr" -CA "$WORK/ca.pem" -CAkey "$WORK/ca.key" -set_serial 1 -days 1 \
    -extfile "$WORK/smtp.ext" -out "$TLS_DIR/cert.pem"; } >/dev/null 2>&1 ||
  { echo "FAIL smtp test certificate: openssl failed" >&2; exit 1; }
chmod 0644 "$TLS_DIR/key.pem" "$TLS_DIR/cert.pem"
SMTP_CA="$(cat "$WORK/ca.pem")"

# Prints one line of enumerated SMTP outcomes (reply codes, TLS error codes), never an input value.
cat >"$WORK/smtp-client.mjs" <<'JS'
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

const plainAuth = Buffer.from(`\0${e.SMTP_USER}\0${e.SMTP_KEY}`).toString('base64');
// Reply texts of api/internal/submission (fixed, never message data) map to tokens; the text is never printed.
const reasons = { 'Must issue a STARTTLS command first': 'starttls_first', 'Authentication required': 'auth_required' };
const status = (r, withReason) => {
	const m = /^\d{3}[ -](\d\.\d{1,3}\.\d{1,3}) (.*)$/.exec(r.lines[r.lines.length - 1]) || [];
	const reason = withReason ? `/${reasons[m[2]] || 'other'}` : '';
	return `${r.code}/${m[1] || 'none'}${reason}`;
};

if (e.SMTP_MODE === 'plaintext') {
	out.push(`ehlo_auth=${authOffered(ehlo)}`);
	out.push(`auth=${status(await cmd(`AUTH PLAIN ${plainAuth}`), false)}`);
	out.push(`mail=${status(await cmd(`MAIL FROM:<${e.SMTP_FROM}>`), true)}`);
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
			`From: ${e.SMTP_FROM_HEADER}`,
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

docker run -d --name "$UI" --network "$NETWORK" \
  --read-only --cap-drop ALL --security-opt no-new-privileges --memory 256m \
  -p "127.0.0.1:${UI_PORT}:9202" \
  -e API_BASE_URL="http://${API}:9201" -e ORIGIN="$ORIGIN" \
  -e ADMIN_API_TOKEN="$ADMIN_API_TOKEN" -e SESSION_SECRET="$SESSION_SECRET" \
  -e ADMIN_PASSWORD="$ADMIN_PASSWORD" \
  "$UI_IMAGE" >/dev/null

# The UI starts first: its healthz must not answer 200 until the API has taken the import.
healthz_start=$SECONDS
while [ $((SECONDS - healthz_start)) -le 3 ]; do
  code="$(ui_curl -o /dev/null -w '%{http_code}' --max-time 1 "$UI_URL/healthz" 2>/dev/null || true)"
  [ "$code" != 200 ] || fail "ui healthz waits for the import" "healthz answered 200 before the api ran"
  sleep 0.5
done
pass "ui healthz waits for the import"

docker run -d --name "$API" --network "$NETWORK" \
  --read-only --cap-drop ALL --security-opt no-new-privileges --memory 96m \
  -v "$VOLUME":/data -p "127.0.0.1:${ENQUEUE_PORT}:9200" -v "$TLS_DIR":/tls:ro \
  -e COMMSGUN_CONFIG="$CONFIG" -e COMMSGUN_ALLOW_FAKE=1 \
  -e ADMIN_API_TOKEN="$ADMIN_API_TOKEN" \
  -e SMTP_ADDR=:9203 -e SMTP_TLS_CERT_FILE=/tls/cert.pem -e SMTP_TLS_KEY_FILE=/tls/key.pem \
  "$API_IMAGE" >/dev/null

wait_ok "api healthz" "$ENQUEUE/healthz"
wait_ok "ui healthz" "$UI_URL/healthz"

email_body='{"channel":"email","to":["'"$RCPT_A"'","'"$RCPT_B"'"],"subject":"smoke","text":"smoke"}'
out="$(enqueue smoke-1 "$APP_KEY" "$email_body" || true)"
expect_eq "enqueue email 202" 202 "${out##*$'\n'}"
out="$(enqueue smoke-1 "$APP_KEY" "$email_body" || true)"
expect_eq "idempotent repeat 200" 200 "${out##*$'\n'}"
case "$out" in
  *'"duplicate":true'*) pass "idempotent repeat is a duplicate" ;;
  *) fail "idempotent repeat is a duplicate" "body lacks \"duplicate\":true" ;;
esac
out="$(enqueue smoke-2 "wrong-${APP_KEY}" "$email_body" || true)"
expect_eq "wrong key 401" 401 "${out##*$'\n'}"
out="$(enqueue smoke-3 "$APP_KEY" '{"channel":"sms","to":["+15551234567"],"body":"smoke"}' || true)"
expect_eq "enqueue sms 202" 202 "${out##*$'\n'}"

code="$(ui_curl -o /dev/null -w '%{http_code}' "$UI_URL/" || true)"
expect_eq "ui unauthenticated GET / is 303" 303 "$code"
location="$(ui_curl -o /dev/null -w '%{redirect_url}' "$UI_URL/" || true)"
case "$location" in
  */login*) pass "ui redirects to /login" ;;
  *) fail "ui redirects to /login" "Location was $location" ;;
esac

code="$(curl -sS -o /dev/null -w '%{http_code}' "$ENQUEUE/admin/v1/stats" || true)"
expect_eq "admin API not on enqueue port" 404 "$code"

ui_curl -D "$WORK/login.headers" -o /dev/null -X POST "$UI_URL/login" \
  -H "Origin: ${ORIGIN}" --data-urlencode 'username=admin' \
  --data-urlencode "password=${ADMIN_PASSWORD}" || true
SESSION="$({ grep -i '^set-cookie: commsgun_session=' "$WORK/login.headers" |
  sed -E 's/^[^=]*=([^;]*).*/\1/' | tr -d '\r'; } || true)"
[ -n "$SESSION" ] || fail "ui login" "no commsgun_session cookie in the response"
pass "ui login"

ui_page() { # path
  ui_curl -H "Cookie: commsgun_session=${SESSION}" "$UI_URL$1"
}

sent_page_lists_both() {
  local page
  page="$(ui_page '/messages?state=sent' || true)"
  case "$page" in
    *"$RCPT_A"*"$RCPT_B"* | *"$RCPT_B"*"$RCPT_A"*) return 0 ;;
    *) return 1 ;;
  esac
}

overview_shows_held() {
  case "$(ui_page / || true)" in *'1 held'*) return 0 ;; *) return 1 ;; esac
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

wait_for "ui lists both recipients as sent" sent_page_lists_both
wait_for "ui overview shows the held sms" overview_shows_held

probe() { # origin -> prints "<body>\n<status>"; the key is fixed, so a repeat must not send again
  ui_curl -w '\n%{http_code}' -X POST "$UI_URL/probe" \
    -H "Cookie: commsgun_session=${SESSION}" -H "Origin: $1" -H 'Content-Type: application/json' \
    -d '{"channel":"email","to":"'"$RCPT_PROBE"'","provider":"fake","key":"smoke-probe-1"}'
}

probe_is_sent() {
  case "$(ui_page '/messages?state=sent&app=ops' || true)" in
    *"$RCPT_PROBE"*) return 0 ;;
    *) return 1 ;;
  esac
}

out="$(probe 'https://evil.example' || true)"
expect_eq "probe from another origin is 403" 403 "${out##*$'\n'}"
for attempt in first repeated; do
  out="$(probe "$ORIGIN" || true)"
  expect_eq "$attempt probe answers 200" 200 "${out##*$'\n'}"
  case "$out" in
    *'"kind":"queued"'*) pass "$attempt probe is queued" ;;
    *) fail "$attempt probe is queued" "body lacks \"kind\":\"queued\"" ;;
  esac
done
wait_for "ui lists the probe as sent by app ops" probe_is_sent

# The SMTP port is never published: the client runs in the UI image on the smoke network.
smtp() { # mode servername app key mail-from -> prints the client's outcome line, or client_error
  local line
  line="$(docker run --rm -i --network "$NETWORK" --read-only --cap-drop ALL --security-opt no-new-privileges \
    -e SMTP_HOST="$API" -e SMTP_PORT=9203 -e SMTP_MODE="$1" -e SMTP_SERVERNAME="$2" -e SMTP_CA="$SMTP_CA" \
    -e SMTP_USER="$3" -e SMTP_KEY="$4" -e SMTP_FROM="$5" -e SMTP_FROM_HEADER="$SMTP_SENDER" \
    -e SMTP_RCPT="$RCPT_SMTP" -e SMTP_MSGID="smoke-${SUFFIX}@${SMTP_NAME}" \
    "$UI_IMAGE" node --input-type=module - <"$WORK/smtp-client.mjs" 2>"$WORK/smtp-client.err" || true)"
  echo "${line:-client_error}"
}

out="$(smtp plaintext "$SMTP_NAME" mailer "$SMTP_KEY" "$SMTP_SENDER_ADDR" || true)"
expect_eq "smtp before STARTTLS refuses AUTH and MAIL" \
  "ehlo_auth=no auth=523/5.7.10 mail=530/5.7.0/starttls_first" "$out"
out="$(smtp starttls "$SMTP_NAME" mailer "$SMTP_KEY" "$SMTP_SENDER_ADDR" || true)"
expect_eq "smtp STARTTLS verifies for ${SMTP_NAME}" "starttls=220 verify=ok" "$out"
out="$(smtp starttls other.smoke.invalid mailer "$SMTP_KEY" "$SMTP_SENDER_ADDR" || true)"
expect_eq "smtp STARTTLS fails verification for another name" \
  "starttls=220 verify=ERR_TLS_CERT_ALTNAME_INVALID" "$out"
out="$(smtp submit "$SMTP_NAME" mailer "$SMTP_KEY" "$SMTP_SENDER_ADDR" || true)"
expect_eq "smtp submission is queued" \
  "starttls=220 verify=ok ehlo_auth=yes auth=235 mail=250 rcpt=250 data=250" "$out"

smtp_message_listed() {
  case "$(ui_page '/messages?app=mailer' || true)" in
    *"$RCPT_SMTP"*) return 0 ;;
    *) return 1 ;;
  esac
}
wait_for "ui lists the smtp message for app mailer" smtp_message_listed

out="$(smtp submit "$SMTP_NAME" mailer "wrong-${SMTP_KEY}" "$SMTP_SENDER_ADDR" || true)"
expect_eq "smtp wrong key is refused" "starttls=220 verify=ok ehlo_auth=yes auth=535" "$out"
out="$(smtp submit "$SMTP_NAME" mailer "$SMTP_KEY" "$OUTSIDE_SENDER_ADDR" || true)"
expect_eq "smtp sender outside the app's senders is refused" \
  "starttls=220 verify=ok ehlo_auth=yes auth=235 mail=550" "$out"
out="$(smtp submit "$SMTP_NAME" smoke "$APP_KEY" "$SMTP_SENDER_ADDR" || true)"
expect_eq "smtp refuses a key without smtp_submission" "starttls=220 verify=ok ehlo_auth=yes auth=535" "$out"
code="$(curl -sS -o /dev/null -w '%{http_code}' -X POST "$ENQUEUE/v1/messages" \
  -H 'X-Commsgun-App: mailer' -H "Authorization: Bearer ${SMTP_KEY}" -H 'Idempotency-Key: smoke-smtp-http' \
  -H 'Content-Type: application/json' -d "$email_body" || true)"
expect_eq "enqueue refuses the smtp-only key 401" 401 "$code"

# The post-restart process is fresh, so the ceiling applies to the larger of the two readings.
api_mem_before="$(mem_mib "$API")"
ui_mem_before="$(mem_mib "$UI")"

docker restart "$API" >/dev/null
wait_ok "api healthz after restart" "$ENQUEUE/healthz"
wait_for "sent messages persisted across api restart" sent_page_lists_both

for c in "$API" "$UI"; do
  rd="$(docker inspect --format '{{.HostConfig.ReadonlyRootfs}}' "$c" || true)"
  expect_eq "read-only rootfs $c" true "$rd"
done
api_user="$(docker inspect --format '{{.Config.User}}' "$API" || true)"
expect_eq "api user" 10001:10001 "$api_user"
ui_uid="$(docker exec "$UI" id -u || true)"
expect_eq "ui uid" 10001 "$ui_uid"

api_mem_after="$(mem_mib "$API")"
ui_mem_after="$(mem_mib "$UI")"
api_mem=$((api_mem_before > api_mem_after ? api_mem_before : api_mem_after))
ui_mem=$((ui_mem_before > ui_mem_after ? ui_mem_before : ui_mem_after))
echo "memory api: before restart ${api_mem_before} MiB, after ${api_mem_after} MiB (limit ${API_MEM_LIMIT_MIB})"
echo "memory ui:  before api restart ${ui_mem_before} MiB, after ${ui_mem_after} MiB (limit ${UI_MEM_LIMIT_MIB})"
if [ "$api_mem" -le "$API_MEM_LIMIT_MIB" ]; then pass "api memory"; else fail "api memory" "${api_mem} MiB"; fi
if [ "$ui_mem" -le "$UI_MEM_LIMIT_MIB" ]; then pass "ui memory"; else fail "ui memory" "${ui_mem} MiB"; fi

# The break-glass CLI shares the volume and uid, with no network; a disabled user's session ends at once.
docker run --rm --network none --read-only --cap-drop ALL --user 10001:10001 -v "$VOLUME":/data \
  "$API_IMAGE" admin disable admin >/dev/null || fail "cli disable admin" "exit $?"
pass "cli disable admin exits 0"
old_cookie=(-H "Cookie: commsgun_session=${SESSION}" -o /dev/null)
code="$(ui_curl "${old_cookie[@]}" -w '%{http_code}' "$UI_URL/" || true)"
location="$(ui_curl "${old_cookie[@]}" -w '%{redirect_url}' "$UI_URL/" || true)"
case "$code $location" in
  "303 "*/login*) pass "disabling a user ends their session" ;;
  *) fail "disabling a user ends their session" "got $code to $location" ;;
esac

echo "smoke: ok"
