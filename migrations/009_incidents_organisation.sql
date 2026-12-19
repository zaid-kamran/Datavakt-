-- Day 11 — give reliability incidents an organisation_id so the shared
-- incident system can scope them like the security ones.
ALTER TABLE incidents
  ADD COLUMN IF NOT EXISTS organisation_id BIGINT REFERENCES organisations(id) ON DELETE SET NULL;

-- Backfill: assign the legacy reliability incidents to organisation 1 for the
-- demo (there is only one organisation in the DB right now — Stavanger).
UPDATE incidents SET organisation_id = 1 WHERE organisation_id IS NULL;

ALTER TABLE incidents
  ADD COLUMN IF NOT EXISTS first_seen_at TIMESTAMPTZ DEFAULT NOW(),
  ADD COLUMN IF NOT EXISTS last_seen_at  TIMESTAMPTZ DEFAULT NOW();

-- backfill from started_at
UPDATE incidents
   SET first_seen_at = started_at,
       last_seen_at  = started_at
 WHERE first_seen_at IS NULL OR last_seen_at IS NULL;