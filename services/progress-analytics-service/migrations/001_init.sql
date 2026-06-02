CREATE SCHEMA IF NOT EXISTS analytics;

CREATE TABLE IF NOT EXISTS analytics.processed_events (
    event_id VARCHAR(80) PRIMARY KEY,
    event_type VARCHAR(120) NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS analytics.user_stats (
    user_id BIGINT PRIMARY KEY,
    workout_count INT NOT NULL DEFAULT 0,
    total_volume NUMERIC(12,2) NOT NULL DEFAULT 0,
    completed_sets INT NOT NULL DEFAULT 0,
    completed_reps INT NOT NULL DEFAULT 0,
    plan_completion_percent NUMERIC(5,2) NOT NULL DEFAULT 0,
    last_event_id VARCHAR(80) NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
