CREATE SCHEMA IF NOT EXISTS recommendations;

CREATE TABLE IF NOT EXISTS recommendations.recommendations (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    type VARCHAR(80) NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
