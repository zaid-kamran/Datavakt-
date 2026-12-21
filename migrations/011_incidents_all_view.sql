CREATE OR REPLACE VIEW incidents_all AS
  SELECT
    'reliability'::text                AS kind,
    id                                  AS id,
    organisation_id                     AS organisation_id,
    COALESCE(failure_class, '')         AS rule,
    'monitor'::text                     AS source,
    COALESCE(description, '')           AS description,
    COALESCE(status, 'open')            AS status,
    first_evidence                      AS evidence,
    COALESCE(occurrences, 1)            AS occurrences,
    COALESCE(first_seen_at, started_at, NOW()) AS first_seen_at,
    COALESCE(last_seen_at, started_at, NOW())  AS last_seen_at,
    resolved_at                         AS resolved_at,
    '-'::text                           AS policy_action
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
    resolved_at,
    policy_action
  FROM security_incidents;