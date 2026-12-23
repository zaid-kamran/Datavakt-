-- Day 4 — the gateway records every AI request it proxies.
CREATE TABLE IF NOT EXISTS gateway_events (
    id BIGSERIAL PRIMARY KEY,
    organisation_id BIGINT NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    ai_system_id BIGINT REFERENCES ai_systems(id) ON DELETE SET NULL,
    model TEXT,
    prompt_preview TEXT,
    prompt_length INT,
    status TEXT NOT NULL,          -- ok | error
    http_status INT,
    latency_ms INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS gateway_events_org_idx ON gateway_events (organisation_id, created_at DESC);