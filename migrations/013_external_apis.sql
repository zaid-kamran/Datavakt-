CREATE TABLE IF NOT EXISTS external_apis (
    id SERIAL PRIMARY KEY,
    organisation_id BIGINT NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    base_url TEXT NOT NULL,
    method TEXT NOT NULL DEFAULT 'GET',
    headers JSONB NOT NULL DEFAULT '{}'::jsonb,
    sample_body JSONB,
    expected_schema JSONB,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS external_api_checks (
    id BIGSERIAL PRIMARY KEY,
    api_id INT NOT NULL REFERENCES external_apis(id) ON DELETE CASCADE,
    organisation_id BIGINT NOT NULL,
    status_code INT,
    latency_ms INT,
    ok BOOLEAN NOT NULL,
    error TEXT,
    sensitive_found TEXT,
    schema_ok BOOLEAN,
    checked_at TIMESTAMPTZ NOT NULL DEFAULT now()
);