-- commsgun's offline rollback (tenant-kit migration spec §7.4; Phase 5b plan Task 13). The files run in name order, in
-- one sqlite3 process and one transaction (00 begins it, 90 commits it), so a failure anywhere leaves main unchanged:
--   main  the legacy volume's commsgun.db, schema_version 2, written here (after the legacy volume's copy is taken);
--   kit   a copy of the kit volume's commsgun.db, taken with sqlite3 .backup once the kit API stopped for good,
--         attached read-only;
--   @now  the rollback time, Unix milliseconds.
-- As uid 10001 with the host's sqlite3 (sqlite 3.40 or later, Debian 12's):
--   cat scripts/rollback/[0-9]*.sql | sqlite3 -bail -batch <legacy>/commsgun.db \
--     -cmd "ATTACH 'file:<kit copy>/commsgun.db?mode=ro' AS kit" -cmd ".parameter set @now $(date +%s%3N)"
-- It prints one line per changed person or request, by id (ids and legacy usernames stay on the host terminal), and
-- counts. It never prints a key, a hash, a subject or a message body.

-- Each guard names what it holds; a CHECK that fails stops the run (-bail) before anything is written.
CREATE TEMP TABLE rollback_guard (
  main_is_legacy_schema_version_2 INTEGER NOT NULL CHECK (main_is_legacy_schema_version_2 = 1),
  kit_has_the_import_marker       INTEGER NOT NULL CHECK (kit_has_the_import_marker = 1),
  now_is_unix_milliseconds        INTEGER NOT NULL CHECK (now_is_unix_milliseconds = 1)
);
INSERT INTO rollback_guard
SELECT
  (SELECT count(*) = 1 AND max(version) = 2 FROM main.schema_version),
  (SELECT count(*) >= 1 FROM kit.tenantkit_import),
  (typeof(@now) = 'integer' AND @now > 1700000000000 AND @now < 4102444800000);

BEGIN IMMEDIATE;
CREATE TEMP TABLE rollback_now AS SELECT @now AS ms, @now / 1000 AS s;
