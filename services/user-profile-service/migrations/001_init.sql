CREATE SCHEMA IF NOT EXISTS profiles;

CREATE TABLE IF NOT EXISTS profiles.profiles (
    user_id BIGINT PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    age INT NOT NULL,
    height_cm NUMERIC(6,2) NOT NULL,
    weight_kg NUMERIC(6,2) NOT NULL,
    goal VARCHAR(80) NOT NULL,
    level VARCHAR(40) NOT NULL,
    equipment TEXT[] NOT NULL DEFAULT '{}',
    limitations TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
