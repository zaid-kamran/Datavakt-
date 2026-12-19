-- Day 10 — the permission table: which (agent, tool) pairs are allowed.
CREATE TABLE IF NOT EXISTS agent_tools (
    id BIGSERIAL PRIMARY KEY,
    agent_id BIGINT NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
    tool TEXT NOT NULL,
    allowed BOOLEAN NOT NULL DEFAULT FALSE,
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (agent_id, tool)
);

CREATE INDEX IF NOT EXISTS agent_tools_agent_idx ON agent_tools (agent_id);