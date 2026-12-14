-- Every request the kit accepted after the cutover goes into legacy with its carried body_hash and its messages, so a
-- sender's retry after the rollback is answered as a duplicate with the real ids (spec §7.4, commsgun). Each message
-- goes in with its attempts rows, by its own state:
--   queued with no attempt        as it is: legacy sends it;
--   sent, or final                as it is, with its provider ids;
--   any other (queued after an attempt, or sending: leased at shutdown)
--                                 failed, error_type unknown, final_at and updated_at the rollback time, the lease, the
--                                 next attempt and the bodies cleared as legacy's failTx clears them; its request is
--                                 printed for the owner and never re-sent.
-- Imported (pre-cutover) requests are left as legacy has them: a message the kit sent that legacy re-submits is
-- deduplicated by Resend by message id, inside its send deadline (spec §7.4). Other writes after the cutover
-- (rate counters, provider pauses) are lost (decision 14).
CREATE TEMP TABLE rollback_requests AS
SELECT r.id, r.app, r.idempotency_key, r.body_hash, r.created_at
FROM kit.requests r
WHERE r.id NOT IN (SELECT id FROM main.requests);

CREATE TEMP TABLE rollback_messages AS
SELECT m.*,
  CASE
    WHEN m.state = 'queued' AND m.attempts = 0 THEN 0
    WHEN m.state IN ('sent', 'delivered', 'bounced', 'complained', 'failed', 'expired') THEN 0
    ELSE 1
  END AS failed_at_rollback
FROM kit.messages m
WHERE m.request_id IN (SELECT id FROM rollback_requests);

INSERT INTO main.requests (id, app, idempotency_key, body_hash, created_at)
SELECT id, app, idempotency_key, body_hash, created_at FROM rollback_requests;

INSERT INTO main.messages (id, request_id, app, channel, recipient, sender, state, hold_reason, attempts, error_type,
  provider, provider_message_id, subject, body_text, body_html, reply_to, sms_body, body_bytes, created_at, updated_at,
  sent_at, final_at, expires_at, next_attempt_at, locked_until, next_poll_at, poll_count, source_ip)
SELECT id, request_id, app, channel, recipient, sender,
  CASE WHEN failed_at_rollback THEN 'failed' ELSE state END,
  hold_reason, attempts,
  CASE WHEN failed_at_rollback THEN 'unknown' ELSE error_type END,
  provider, provider_message_id,
  CASE WHEN failed_at_rollback THEN NULL ELSE subject END,
  CASE WHEN failed_at_rollback THEN NULL ELSE body_text END,
  CASE WHEN failed_at_rollback THEN NULL ELSE body_html END,
  CASE WHEN failed_at_rollback THEN NULL ELSE reply_to END,
  CASE WHEN failed_at_rollback THEN NULL ELSE sms_body END,
  body_bytes, created_at,
  CASE WHEN failed_at_rollback THEN (SELECT ms FROM rollback_now) ELSE updated_at END,
  sent_at,
  CASE WHEN failed_at_rollback THEN (SELECT ms FROM rollback_now) ELSE final_at END,
  expires_at,
  CASE WHEN failed_at_rollback THEN NULL ELSE next_attempt_at END,
  CASE WHEN failed_at_rollback THEN NULL ELSE locked_until END,
  next_poll_at, poll_count, source_ip
FROM rollback_messages
ORDER BY created_at, id;

INSERT INTO main.attempts (message_id, n, started_at, duration_ms, outcome, error_type, provider_status,
  provider_error, message)
SELECT a.message_id, a.n, a.started_at, a.duration_ms, a.outcome, a.error_type, a.provider_status, a.provider_error,
  a.message
FROM kit.attempts a
WHERE a.message_id IN (SELECT id FROM rollback_messages);

SELECT 'request failed at rollback, not re-sent: ' || request_id
FROM rollback_messages WHERE failed_at_rollback GROUP BY request_id ORDER BY request_id;
SELECT 'requests carried: ' || (SELECT count(*) FROM rollback_requests);
SELECT 'messages carried: ' || count(*) || ' (queued ' || coalesce(sum(state = 'queued' AND NOT failed_at_rollback), 0)
  || ', sent or final ' || coalesce(sum(state <> 'queued' AND NOT failed_at_rollback), 0)
  || ', failed at rollback ' || coalesce(sum(failed_at_rollback), 0) || ')'
FROM rollback_messages;
