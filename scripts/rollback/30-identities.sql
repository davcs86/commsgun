-- Each legacy single sign-on identity follows the kit's (spec §7.4: every kit relink applied as the replaced subject
-- on the matching legacy row, commsgun identities by issuer):
--   the kit has the same issuer and subject for the user   kept;
--   the kit has exactly one other subject from that issuer  relinked: the row takes the kit's subject;
--   the kit has none from that issuer                       unlinked: the row is deleted, so legacy refuses that
--                                                           sign-in;
--   the kit has several, none the legacy one                deleted as well and printed (legacy holds one per issuer).
-- An identity linked in the kit to a user who had none from that issuer in legacy is not added (it would grant a
-- sign-in legacy never had); those are counted. Rows are deleted before any is written back, so a subject moved from
-- one person to another never collides with legacy's UNIQUE (issuer, subject).
CREATE TEMP TABLE rollback_identities AS
SELECT l.user_id, l.issuer, l.subject,
  (SELECT count(*) FROM kit.identities k WHERE k.user_id = l.user_id AND k.issuer = l.issuer) AS kit_count,
  EXISTS (SELECT 1 FROM kit.identities k WHERE k.user_id = l.user_id AND k.issuer = l.issuer
    AND k.subject = l.subject) AS kept,
  (SELECT min(k.subject) FROM kit.identities k WHERE k.user_id = l.user_id AND k.issuer = l.issuer) AS kit_subject
FROM main.identities l;

DELETE FROM main.identities
WHERE (user_id, issuer) IN (SELECT user_id, issuer FROM rollback_identities WHERE NOT kept);

INSERT INTO main.identities (user_id, issuer, subject, created_at)
SELECT user_id, issuer, kit_subject, (SELECT ms FROM rollback_now)
FROM rollback_identities WHERE NOT kept AND kit_count = 1;

SELECT CASE WHEN r.kit_count = 0 THEN 'unlinked: ' WHEN r.kit_count = 1 THEN 'relinked: '
    ELSE 'unlinked, several identities from the issuer in the kit: ' END || r.user_id || ' ' || u.username
FROM rollback_identities r JOIN main.users u ON u.id = r.user_id
WHERE NOT r.kept ORDER BY r.kit_count, r.user_id;
SELECT 'identities linked in the kit, not added: ' || count(*)
FROM kit.identities k
WHERE k.issuer <> 'local' AND k.user_id IN (SELECT id FROM main.users)
  AND (k.user_id, k.issuer) NOT IN (SELECT user_id, issuer FROM rollback_identities);
