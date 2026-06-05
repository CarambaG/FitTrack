CREATE SCHEMA IF NOT EXISTS files;

CREATE TABLE IF NOT EXISTS files.files (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    object_key TEXT NOT NULL,
    content_type VARCHAR(120) NOT NULL,
    public_url TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
