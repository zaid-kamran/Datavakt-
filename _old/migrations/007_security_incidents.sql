-- Day 7 — security incidents created by the gateway policy engine.
CREATE TABLE IF NOT EXISTS security_incidents (
    id BIGSERIAL PRIMARY KEY,
    organisation_id BIGINT NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    ai_system_id BIGINT REFERENCES ai_systems(id) ON DELETE SET NULL,
    gateway_event_id BIGINT REFERENCES gateway_events(id) ON DELETE SET NULL,
    policy_rule TEXT NOT NULL,
    policy_action TEXT NOT NULL,
    reason TEXT NOT NULL,
    evidence JSONB,
    status TEXT NOT NULL DEFAULT 'open',
    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    occurrences   INTEGER NOT NULL DEFAULT 1,
    resolved_at   TIMESTAMPTZ,
    resolved_by   TEXT,
    CHECK (status IN ('open', 'resolved'))
);

CREATE INDEX IF NOT EXISTS security_incidents_org_idx
    ON security_incidents (organisation_id, first_seen_at DESC);

-- One OPEN incident per (org, system, rule). Duplicates increment occurrences.
CREATE UNIQUE INDEX IF NOT EXISTS security_incidents_one_open
    ON security_incidents (organisation_id, ai_system_id, policy_rule)
    WHERE status = 'open';