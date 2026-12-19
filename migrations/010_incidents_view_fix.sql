-- Fix the reliability `incidents` table so it carries the same
-- timestamp fields as security_incidents — so the shared view can read both.
ALTER TABLE incidents
  ADD COLUMN IF NOT EXISTS first_seen_at TIMESTAMPTZ DEFAULT NOW(),
  ADD COLUMN IF NOT EXISTS last_seen_at  TIMESTAMPTZ DEFAULT NOW();

UPDATE incidents
   SET first_seen_at = started_at,
       last_seen_at  = started_at
 WHERE first_seen_at IS NULL OR last_seen_at IS NULL;

CREATE OR REPLACE VIEW incidents_all AS
  SELECT
    'reliability'::text                        AS kind,
    id                                         AS id,
    organisation_id                            AS organisation_id,
    COALESCE(failure_class, '')                AS rule,
    'monitor'::text                            AS source,
    COALESCE(description, '')                  AS description,
    COALESCE(status, 'open')                   AS status,
    first_evidence                             AS evidence,
    COALESCE(occurrences, 1)                   AS occurrences,
    COALESCE(first_seen_at, started_at, NOW()) AS first_seen_at,
    COALESCE(last_seen_at, started_at, NOW())  AS last_seen_at,
    resolved_at                                AS resolved_at
  FROM incidents
  UNION ALL
  SELECT
    'security'::text,
    id,
    organisation_id,
    policy_rule,
    policy_action,
    reason,
    status,
    evidence,
    occurrences,
    first_seen_at,
    last_seen_at,
    resolved_at
  FROM security_incidents;
