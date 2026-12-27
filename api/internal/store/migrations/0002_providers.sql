-- The providers each channel sends through, managed in the dashboard. Times are unix milliseconds, as in commsgun's
-- other tables (0001). credential is sealed; a deleted row stays without it, so its id is never used again.
CREATE TABLE providers (
  channel    TEXT NOT NULL,
  id         TEXT NOT NULL,
  type       TEXT NOT NULL,
  label      TEXT NOT NULL,
  domain     TEXT NOT NULL DEFAULT '',
  region     TEXT NOT NULL DEFAULT '',
  credential BLOB,
  per_minute INTEGER NOT NULL CHECK (per_minute > 0),
  per_day    INTEGER CHECK (per_day > 0),
  per_month  INTEGER CHECK (per_month > 0),
  enabled    INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)),
  turn       INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  deleted_at INTEGER,
  PRIMARY KEY (channel, id)
) STRICT;
CREATE UNIQUE INDEX providers_label ON providers (channel, lower(label)) WHERE deleted_at IS NULL;

-- Until pinned_until only the message's own provider may send it again.
ALTER TABLE messages ADD COLUMN pinned_until INTEGER;
ALTER TABLE attempts ADD COLUMN provider TEXT;
