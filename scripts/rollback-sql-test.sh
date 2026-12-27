#!/usr/bin/env bash
# The rollback SQL (scripts/rollback/*.sql) on databases built here, with the host's sqlite3 as the runbook runs it:
# legacy's from the committed fixtures (testdata/legacy, written by the legacy code), the kit's from the kit's own
# migrations at go.mod's version plus commsgun's, filled as the importer fills it, then changed as the kit would change
# it after a cutover. Every branch of the SQL is held: each message state, each access reason, relink, unlink, an
# ambiguous identity, a link made in the kit, a reset password, sessions, a second run that changes nothing, the
# guards, and one transaction. Needs bash, sqlite3 (3.40 or later) and Go (for the kit module's directory). Tenant-owned.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
FIXTURES="${ROOT}/testdata/legacy"
KITDIR="$(cd "$ROOT" && go mod download github.com/davcs86/homelab-tenant-kit/go &&
  go list -m -f '{{.Dir}}' github.com/davcs86/homelab-tenant-kit/go)"
[ -d "${KITDIR}/migrate/kit/sqlite" ] || { echo "FAIL kit: no migrations under the kit module's directory" >&2; exit 1; }
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

pass() { echo "PASS $1"; }
fail() {
  echo "FAIL $1${2:+: $2}" >&2
  [ ! -f "${WORK}/out" ] || sed 's/^/out| /' "${WORK}/out" >&2
  exit 1
}
q() { sqlite3 -batch "$@"; }

ISSUER=https://auth.legacy.example
NOW_S=$(($(date +%s)))
NOW=$((NOW_S * 1000))
ADMIN=f7623697-e0ba-42e7-a1be-f9a7739bf3b0
ALICE=57aea77a-d014-44d4-aa47-88924b536b5a
DAVE=373eb88b-362c-46cd-9c5b-aea7221c9523
ALICE2=a05f92bd-a7c4-40d6-a681-db1087b67fa1
OPS=50f9576c-6dc6-4548-88ab-e69ec968a369
CAROL=722baa55-fadf-4024-9f69-f1da62dd66cb
# The kit's hash after a reset: a test value in argon2id PHC form, never a real hash.
# shellcheck disable=SC2016 # the PHC string's dollars are literal
RESET_HASH='$argon2id$v=19$m=19456,t=2,p=1$cmVzZXQ$cmVzZXQ'

# --- legacy: the messages fixture with the users fixture's users, identities and sessions --------------------------
legacy() {
  cp "${FIXTURES}/commsgun-v2-messages.db" "$1"
  q "$1" "ATTACH 'file:${FIXTURES}/commsgun-v2-users.db?immutable=1' AS u;
    INSERT INTO users SELECT * FROM u.users; INSERT INTO identities SELECT * FROM u.identities;
    INSERT INTO sessions SELECT * FROM u.sessions;"
  # The sessions as live ones, so deleting them is seen.
  q "$1" "UPDATE sessions SET expires_at = ${NOW} + 3600000;"
}

# --- kit: its migrations, commsgun's, the marker, the import as importer.ImportUsers writes it --------------------
kit() {
  local db="$1" f
  for f in "${KITDIR}"/migrate/kit/sqlite/*.sql "${ROOT}"/api/internal/store/migrations/*.sql; do q "$db" <"$f"; done
  q "$db" "
    CREATE TABLE tenantkit_import (source_kind TEXT NOT NULL, source_value TEXT NOT NULL, source_path TEXT NOT NULL,
      source_size INTEGER NOT NULL, source_sha256 TEXT NOT NULL, wal_size INTEGER NOT NULL, wal_sha256 TEXT NOT NULL,
      counts TEXT NOT NULL, imported_at INTEGER NOT NULL) STRICT;
    INSERT INTO tenantkit_import VALUES ('schema_version', '2', '/legacy/commsgun.db', 0, '', 0, '', '{}', ${NOW_S} - 3600);
    INSERT INTO roles VALUES ('admin');
    ATTACH '$2' AS l;
    INSERT INTO requests SELECT * FROM l.requests; INSERT INTO messages SELECT *, NULL FROM l.messages;
    INSERT INTO attempts SELECT *, NULL FROM l.attempts;
    INSERT INTO users (id, username, disabled, created_at, updated_at)
      SELECT id, CASE id WHEN '${ALICE2}' THEN 'alice-a05f92' ELSE ltrim(username, '_.-') END, disabled,
        created_at / 1000, updated_at / 1000 FROM l.users;
    INSERT INTO identities (user_id, issuer, subject, secret_hash) SELECT id, 'local', id, password_hash FROM l.users;
    INSERT INTO identities (user_id, issuer, subject) SELECT user_id, issuer, subject FROM l.identities;
    INSERT INTO directory_roles SELECT u.id, 'admin' FROM l.users u
      WHERE u.disabled = 0 AND EXISTS (SELECT 1 FROM l.identities i WHERE i.user_id = u.id);
    INSERT INTO assignments SELECT u.id, 'admin' FROM l.users u
      WHERE NOT EXISTS (SELECT 1 FROM l.identities i WHERE i.user_id = u.id);
    UPDATE users SET checked_at = ${NOW_S} - 60;"
}

# After the cutover, in the kit: five requests (K1 queued, K2 sent, K3 queued after an attempt, K4 sending, K5 one
# delivered and one queued), and the people changes below.
changes() {
  local t=$((NOW - 600000))
  q "$1" "
    INSERT INTO requests VALUES
      ('k1', 'xstockstrat', 'k-1', X'01', ${t}), ('k2', 'xstockstrat', 'k-2', X'02', ${t}),
      ('k3', 'ops', 'k-3', X'03', ${t}), ('k4', 'ops', 'k-4', X'04', ${t}), ('k5', 'authelia', 'k-5', X'05', ${t});
    INSERT INTO messages (id, request_id, app, channel, recipient, sender, state, attempts, provider,
        provider_message_id, subject, body_text, body_html, reply_to, body_bytes, created_at, updated_at, sent_at,
        final_at, expires_at, next_attempt_at, locked_until, next_poll_at, poll_count) VALUES
      ('m1', 'k1', 'xstockstrat', 'email', 'q@x.invalid', 'a@x.invalid', 'queued', 0, 'resend', NULL, 's', 't', 'h', 'r', 1,
        ${t}, ${t}, NULL, NULL, ${t} + 3600000, ${t}, NULL, NULL, 0),
      ('m2', 'k2', 'xstockstrat', 'email', 's@x.invalid', 'a@x.invalid', 'sent', 1, 'resend', 're_k2', 's', 't', 'h', NULL, 1,
        ${t}, ${t}, ${t}, NULL, ${t} + 3600000, NULL, NULL, ${t} + 60000, 1),
      ('m3', 'k3', 'ops', 'email', 'r@x.invalid', 'a@x.invalid', 'queued', 1, 'resend', NULL, 's', 't', 'h', 'r', 1,
        ${t}, ${t}, NULL, NULL, ${t} + 3600000, ${t} + 60000, NULL, NULL, 0),
      ('m4', 'k4', 'ops', 'email', 'w@x.invalid', 'a@x.invalid', 'sending', 0, 'resend', NULL, 's', 't', 'h', 'r', 1,
        ${t}, ${t}, NULL, NULL, ${t} + 3600000, ${t}, ${NOW} + 30000, NULL, 0),
      ('m5a', 'k5', 'authelia', 'email', 'd@x.invalid', 'a@x.invalid', 'delivered', 1, 'resend', 're_k5a', NULL, NULL, NULL,
        NULL, 1, ${t}, ${t}, ${t}, ${t}, ${t} + 3600000, NULL, NULL, NULL, 1),
      ('m5b', 'k5', 'authelia', 'email', 'e@x.invalid', 'a@x.invalid', 'queued', 0, 'resend', NULL, 's', 't', NULL, NULL, 1,
        ${t}, ${t}, NULL, NULL, ${t} + 3600000, ${t}, NULL, NULL, 0);
    INSERT INTO attempts VALUES ('m2', 1, ${t}, 10, 'accepted', NULL, 200, NULL, '', 'resend'),
      ('m3', 1, ${t}, 10, 'retryable', 'provider_unavailable', 503, 'internal_server_error', '', 'resend'),
      ('m5a', 1, ${t}, 10, 'accepted', NULL, 200, NULL, '', NULL);
    -- disabled; no_role (a local user revoked); unverified (the last check two days ago); a relink; an unlink; an
    -- ambiguous issuer; a link made in the kit (with the role the sign-in records); a reset; enabled in the kit only;
    -- a user created in the kit.
    UPDATE users SET disabled = 1 WHERE id = '${ALICE2}';
    DELETE FROM assignments WHERE user_id = '${OPS}';
    UPDATE users SET checked_at = ${NOW_S} - 172800, signed_in_at = ${NOW_S} - 172800 WHERE id = '${ALICE}';
    UPDATE identities SET subject = 'sub-carol-2' WHERE user_id = '${CAROL}' AND issuer = '${ISSUER}';
    DELETE FROM identities WHERE user_id = '${DAVE}' AND issuer = '${ISSUER}';
    UPDATE users SET disabled = 0 WHERE id = '${DAVE}';
    INSERT INTO identities (user_id, issuer, subject) VALUES ('${ALICE}', '${ISSUER}', 'sub-alice-b');
    UPDATE identities SET subject = 'sub-alice-a' WHERE user_id = '${ALICE}' AND subject = 'sub-alice';
    INSERT INTO identities (user_id, issuer, subject) VALUES ('${ADMIN}', '${ISSUER}', 'sub-admin');
    INSERT INTO directory_roles VALUES ('${ADMIN}', 'admin');
    UPDATE identities SET secret_hash = '${RESET_HASH}' WHERE user_id = '${ADMIN}' AND issuer = 'local';
    INSERT INTO users (id, username, disabled, created_at, updated_at) VALUES ('eve-id', 'eve', 0, ${NOW_S}, ${NOW_S});"
}

rollback() { # legacy kit [now]
  local args=(-cmd "ATTACH 'file:$2?mode=ro' AS kit")
  [ $# -lt 3 ] || args+=(-cmd ".parameter set @now $3")
  cat "${ROOT}"/scripts/rollback/[0-9]*.sql | sqlite3 -bail -batch "$1" "${args[@]}" >"${WORK}/out" 2>&1
}
has() { grep -qxF "$1" "${WORK}/out" || fail "$2" "no line: $1"; }
eq() { [ "$2" = "$3" ] || fail "$1" "got '$2', want '$3'"; }

L="${WORK}/legacy.db" K="${WORK}/kit.db"
legacy "$L"
kit "$K" "$L"
changes "$K"
legacy_requests="$(q "$L" 'SELECT count(*) FROM requests')"
before="$(q "$L" "SELECT id || '|' || state || '|' || attempts FROM messages ORDER BY id")"

# --- the guards: nothing is written --------------------------------------------------------------------------------
sum() { q "$1" .dump | sha256sum; }
s0="$(sum "$L")"
if rollback "$L" "$K"; then fail "guard @now" "ran without @now"; fi
grep -q 'now_is_unix_milliseconds' "${WORK}/out" || fail "guard @now" "not refused by its guard"
cp "$K" "${WORK}/kit-as-legacy.db"
if rollback "${WORK}/kit-as-legacy.db" "$K" "$NOW"; then fail "guard schema" "ran on a kit database as main"; fi
q "$K" ".backup '${WORK}/nomarker.db'" && q "${WORK}/nomarker.db" 'DELETE FROM tenantkit_import'
if rollback "$L" "${WORK}/nomarker.db" "$NOW"; then fail "guard marker" "ran without the import marker"; fi
grep -q 'kit_has_the_import_marker' "${WORK}/out" || fail "guard marker" "not refused by its guard"
eq "guards" "$(sum "$L")" "$s0"
pass "the guards refuse a missing @now, a main that is not schema_version 2 and a kit without the marker; nothing written"

# --- one transaction: a failure in the last file leaves main as it was ------------------------------------------------
cp "$L" "${WORK}/late.db"
q "${WORK}/late.db" "CREATE TRIGGER late BEFORE DELETE ON sessions BEGIN SELECT RAISE(ABORT, 'late failure'); END;"
c0="$(sum "${WORK}/late.db")"
if rollback "${WORK}/late.db" "$K" "$NOW"; then fail "one transaction" "a failure in 50-sessions.sql did not stop it"; fi
grep -q 'late failure' "${WORK}/out" || fail "one transaction" "it failed, but not at the forced failure"
eq "one transaction" "$(sum "${WORK}/late.db")" "$c0"
pass "a failure in 50-sessions.sql rolls back what 10- to 40- wrote: main unchanged"

# --- the rollback ----------------------------------------------------------------------------------------------------
rollback "$L" "$K" "$NOW" || fail "rollback" "exit $?"
has "rollback applied" "rollback"

# Requests and messages.
has "requests carried: 5" "requests"
has "messages carried: 6 (queued 2, sent or final 2, failed at rollback 2)" "requests"
has "request failed at rollback, not re-sent: k3" "requests"
has "request failed at rollback, not re-sent: k4" "requests"
[ "$(grep -c '^request failed at rollback' "${WORK}/out")" = 2 ] || fail "requests" "not exactly k3 and k4 printed"
eq "requests" "$(q "$L" 'SELECT count(*) FROM requests')" "$((legacy_requests + 5))"
eq "body_hash" "$(q "$L" "SELECT group_concat(hex(body_hash), ',') FROM (SELECT body_hash FROM requests WHERE id LIKE 'k_' ORDER BY id)")" "01,02,03,04,05"
eq "m1 queued" "$(q "$L" "SELECT state, attempts, subject, body_text, next_attempt_at IS NOT NULL FROM messages WHERE id = 'm1'")" "queued|0|s|t|1"
eq "m5b queued" "$(q "$L" "SELECT state, attempts FROM messages WHERE id = 'm5b'")" "queued|0"
eq "m2 sent" "$(q "$L" "SELECT state, provider_message_id, poll_count, next_poll_at IS NOT NULL FROM messages WHERE id = 'm2'")" "sent|re_k2|1|1"
eq "m5a delivered" "$(q "$L" "SELECT state, provider_message_id, final_at IS NOT NULL FROM messages WHERE id = 'm5a'")" "delivered|re_k5a|1"
for m in m3 m4; do
  eq "$m failed" "$(q "$L" "SELECT state, error_type, final_at, updated_at, locked_until IS NULL, next_attempt_at IS NULL,
    coalesce(subject, body_text, body_html, reply_to, sms_body) IS NULL FROM messages WHERE id = '$m'")" \
    "failed|unknown|${NOW}|${NOW}|1|1|1"
done
eq "m3 attempts" "$(q "$L" "SELECT attempts FROM messages WHERE id = 'm3'")" "1"
eq "attempt rows" "$(q "$L" "SELECT group_concat(message_id || ':' || n || ':' || outcome, ',') FROM (SELECT * FROM attempts WHERE message_id IN ('m2', 'm3', 'm5a') ORDER BY message_id)")" "m2:1:accepted,m3:1:retryable,m5a:1:accepted"
eq "imported messages" "$(q "$L" "SELECT id || '|' || state || '|' || attempts FROM messages WHERE request_id NOT LIKE 'k_' ORDER BY id")" "$before"
pass "requests carried with body_hash: queued and sent or final as they are, queued-after-an-attempt and sending failed unknown with bodies cleared; imported ones untouched"

# Access.
has "disabled (disabled): ${ALICE2} _alice" "access"
has "disabled (no_role): ${OPS} .ops" "access"
has "disabled (unverified): ${ALICE} alice" "access"
has "people disabled: 3" "access"
has "enabled in the kit, left disabled in legacy: ${DAVE} dave" "access"
has "people created in the kit, not carried: 1" "access"
eq "access" "$(q "$L" "SELECT group_concat(username || '=' || disabled, ',') FROM (SELECT * FROM users ORDER BY username)")" \
  "-carol.sso=0,.ops=1,_alice=1,admin=0,alice=1,bob=1,dave=1"
pass "disabled for the kit's disable, a revoked role and the 24-hour bound, with legacy usernames; nobody enabled"

# Identities.
has "relinked: ${CAROL} -carol.sso" "identities"
has "unlinked: ${DAVE} dave" "identities"
has "unlinked, several identities from the issuer in the kit: ${ALICE} alice" "identities"
has "identities linked in the kit, not added: 1" "identities"
eq "identities" "$(q "$L" "SELECT group_concat(user_id || '=' || subject, ',') FROM (SELECT * FROM identities ORDER BY user_id)")" \
  "${CAROL}=sub-carol-2"
pass "a relink takes the kit's subject; an unlink and an ambiguous issuer delete the row; a kit-only link is not added"

# Passwords and sessions.
has "password replaced: ${ADMIN} admin" "passwords"
[ "$(grep -c '^password replaced' "${WORK}/out")" = 1 ] || fail "passwords" "not only admin's password replaced"
eq "passwords" "$(q "$L" "SELECT password_hash FROM users WHERE id = '${ADMIN}'")" "$RESET_HASH"
has "legacy sessions deleted: 2" "sessions"
eq "sessions" "$(q "$L" 'SELECT count(*) FROM sessions')" 0
pass "a reset password replaces the legacy hash; every legacy session is deleted"

# --- a second run changes nothing ----------------------------------------------------------------------------------
s1="$(q "$L" "SELECT * FROM requests ORDER BY id; SELECT * FROM messages ORDER BY id; SELECT * FROM attempts ORDER BY message_id, n;
  SELECT * FROM users ORDER BY id; SELECT * FROM identities ORDER BY user_id; SELECT * FROM sessions;" | sha256sum)"
rollback "$L" "$K" "$((NOW + 1000))" || fail "second run" "exit $?"
has "requests carried: 0" "second run"
has "people disabled: 0" "second run"
has "legacy sessions deleted: 0" "second run"
! grep -qE '^(relinked|unlinked|password replaced|request failed)' "${WORK}/out" || fail "second run" "it changed something again"
eq "second run" "$(q "$L" "SELECT * FROM requests ORDER BY id; SELECT * FROM messages ORDER BY id; SELECT * FROM attempts ORDER BY message_id, n;
  SELECT * FROM users ORDER BY id; SELECT * FROM identities ORDER BY user_id; SELECT * FROM sessions;" | sha256sum)" "$s1"
pass "a second run carries nothing and changes nothing"
echo "rollback-sql-test: ok"
