-- A password set or reset in the kit replaces the legacy hash, so a password the kit retired stops working in legacy
-- (spec §7.4: people with reset passwords). Both are argon2id PHC strings, which legacy's password package verifies
-- with the parameters the string carries. A kit user with no local identity keeps the legacy hash.
CREATE TEMP TABLE rollback_passwords AS
SELECT u.id, u.username, k.secret_hash
FROM main.users u
JOIN kit.identities k ON k.user_id = u.id AND k.issuer = 'local'
WHERE k.secret_hash IS NOT NULL AND k.secret_hash <> u.password_hash;

UPDATE main.users
SET password_hash = (SELECT p.secret_hash FROM rollback_passwords p WHERE p.id = users.id),
  updated_at = (SELECT ms FROM rollback_now)
WHERE id IN (SELECT id FROM rollback_passwords);

SELECT 'password replaced: ' || id || ' ' || username FROM rollback_passwords ORDER BY id;
