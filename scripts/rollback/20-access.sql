-- Access the kit took away since the cutover is applied to legacy as disabled = 1 (spec §7.4): legacy has no role
-- groups and admits anyone in the tenant group, so disabling is what keeps out a person the kit cut off. A legacy user
-- who is enabled in legacy is disabled when, in the kit at this export:
--   absent      the kit has no user with their id (the importer keeps ids);
--   disabled    the kit user is disabled;
--   no_role     they do not hold admin, by the kit's own rule (go/acl UserRoles): a user with an identity other than
--               local holds the roles directory_roles records, any other user the roles assignments records;
--   unverified  enabled, with such an identity, and past decision 20's 24-hour bound counted as the kit counts it
--               (go/directory lastSuccess): the last successful check, else the last sign-in, else the import
--               marker's time. The runbook runs the kit's recheck verb first, so this uses its verdicts.
-- People enabled in the kit but disabled here for no_role or unverified are printed with their legacy username
-- (decision 21 may have renamed them in the kit), for the admin to re-enable with the CLI's enable once their
-- membership is confirmed. Nobody is enabled here: a person enabled in the kit but disabled in legacy is only printed.
CREATE TEMP TABLE rollback_access AS
SELECT u.id, u.username, u.disabled AS legacy_disabled, k.id IS NOT NULL AS in_kit, k.disabled AS kit_disabled,
  CASE
    WHEN EXISTS (SELECT 1 FROM kit.identities i WHERE i.user_id = u.id AND i.issuer <> 'local')
      THEN EXISTS (SELECT 1 FROM kit.directory_roles d WHERE d.user_id = u.id AND d.role = 'admin')
    ELSE EXISTS (SELECT 1 FROM kit.assignments a WHERE a.user_id = u.id AND a.role = 'admin')
  END AS holds_admin,
  k.disabled = 0
    AND EXISTS (SELECT 1 FROM kit.identities i WHERE i.user_id = u.id AND i.issuer <> 'local')
    AND coalesce(k.checked_at, k.signed_in_at, (SELECT coalesce(max(imported_at), 0) FROM kit.tenantkit_import))
      < (SELECT s FROM rollback_now) - 86400 AS unverified
FROM main.users u
LEFT JOIN kit.users k ON k.id = u.id;

CREATE TEMP TABLE rollback_disable AS
SELECT id, username,
  CASE
    WHEN NOT in_kit THEN 'absent'
    WHEN kit_disabled THEN 'disabled'
    WHEN NOT holds_admin THEN 'no_role'
    ELSE 'unverified'
  END AS reason
FROM rollback_access
WHERE legacy_disabled = 0 AND (NOT in_kit OR kit_disabled OR NOT holds_admin OR unverified);

UPDATE main.users SET disabled = 1, updated_at = (SELECT ms FROM rollback_now)
WHERE id IN (SELECT id FROM rollback_disable);

SELECT 'disabled (' || reason || '): ' || id || ' ' || username FROM rollback_disable ORDER BY reason, id;
SELECT 'enabled in the kit, left disabled in legacy: ' || id || ' ' || username
FROM rollback_access WHERE legacy_disabled = 1 AND in_kit AND NOT kit_disabled ORDER BY id;
SELECT 'people disabled: ' || (SELECT count(*) FROM rollback_disable);
SELECT 'people created in the kit, not carried: '
  || (SELECT count(*) FROM kit.users k WHERE k.id NOT IN (SELECT id FROM main.users));
