-- Every legacy session is deleted. Sessions were not carried into the kit (§4.3.6), so each row here predates the
-- cutover; the kit ended or replaced them (a disable, an unlink, a relink, a reset, the 24-hour bound) and legacy
-- cannot tell which, so none revives. A session lasts 12 hours, so this only asks people who signed in shortly
-- before the cutover to sign in again.
SELECT 'legacy sessions deleted: ' || count(*) FROM main.sessions;
DELETE FROM main.sessions;
