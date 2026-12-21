CREATE TABLE IF NOT EXISTS monitored_sources (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    url VARCHAR(255) NOT NULL,
    status VARCHAR(50) DEFAULT 'active',
    method VARCHAR(10) DEFAULT 'GET',
    timeout_ms INT DEFAULT 2000,
    required_fields JSONB DEFAULT '[]',
    field_types JSONB DEFAULT '{}',
    freshness_field VARCHAR(255),
    freshness_max_age_s INT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS monitoring_history (
    id SERIAL PRIMARY KEY,
    source_id INT REFERENCES monitored_sources(id) ON DELETE CASCADE,
    status_code INT,
    response_time_ms INT,
    passed BOOLEAN,
    failure_class VARCHAR(50),
    evidence JSONB,
    checked_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS schema_snapshots (
    id SERIAL PRIMARY KEY,
    source_id INT REFERENCES monitored_sources(id) ON DELETE CASCADE,
    keys_json JSONB NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS incidents (
    id SERIAL PRIMARY KEY,
    source_id INT REFERENCES monitored_sources(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    status VARCHAR(20) DEFAULT 'open',
    failure_class VARCHAR(50),
    severity VARCHAR(20),
    first_evidence JSONB,
    occurrences INT DEFAULT 1,
    first_seen_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_seen_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    resolved_at TIMESTAMP
);