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
  FROM security_incidents
  UNION ALL
  SELECT
    'external_api'::text,
    id,
    organisation_id,
    'external_api_' || COALESCE(status_code::text, 'error'),
    'external_api_check',
    COALESCE(error, 'External API check failed'),
    CASE WHEN ok THEN 'resolved' ELSE 'open' END,
    NULL::jsonb,
    1,
    checked_at,
    checked_at,
    CASE WHEN ok THEN checked_at ELSE NULL END,
    CASE WHEN ok THEN 'allow' ELSE 'block' END
  FROM external_api_checks
  WHERE NOT ok;