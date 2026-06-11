CREATE SCHEMA IF NOT EXISTS auth;
CREATE TABLE IF NOT EXISTS auth.users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name VARCHAR(120) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE IF NOT EXISTS auth.sessions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
    refresh_token TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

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

CREATE SCHEMA IF NOT EXISTS exercises;
CREATE TABLE IF NOT EXISTS exercises.exercises (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(180) NOT NULL,
    muscle_group VARCHAR(80) NOT NULL,
    equipment VARCHAR(80) NOT NULL,
    difficulty VARCHAR(40) NOT NULL,
    technique TEXT NOT NULL,
    contraindications TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO exercises.exercises (name, muscle_group, equipment, difficulty, technique, contraindications)
VALUES
('Barbell Squat', 'legs', 'barbell', 'intermediate', 'Keep neutral spine, descend under control, drive through mid-foot.', ARRAY['acute knee injury']),
('Bench Press', 'chest', 'barbell', 'intermediate', 'Retract scapulae, control the bar, press vertically.', ARRAY['shoulder pain']),
('Lat Pulldown', 'back', 'machine', 'beginner', 'Pull elbows down, avoid swinging, pause near upper chest.', ARRAY[]::TEXT[]),
('Goblet Squat', 'legs', 'dumbbell', 'beginner', 'Hold dumbbell near chest, squat with stable knees.', ARRAY[]::TEXT[])
ON CONFLICT DO NOTHING;

CREATE SCHEMA IF NOT EXISTS plans;
CREATE TABLE IF NOT EXISTS plans.plans (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title VARCHAR(180) NOT NULL,
    goal VARCHAR(80) NOT NULL,
    days_per_week INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE SCHEMA IF NOT EXISTS tracking;
CREATE TABLE IF NOT EXISTS tracking.workouts (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'planned',
    started_at TIMESTAMPTZ NULL,
    finished_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE IF NOT EXISTS tracking.workout_exercises (
    id BIGSERIAL PRIMARY KEY,
    workout_id BIGINT NOT NULL REFERENCES tracking.workouts(id) ON DELETE CASCADE,
    exercise_id BIGINT NOT NULL DEFAULT 0,
    exercise_name VARCHAR(255) NOT NULL,
    position INT NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS tracking.workout_sets (
    id BIGSERIAL PRIMARY KEY,
    workout_exercise_id BIGINT NOT NULL REFERENCES tracking.workout_exercises(id) ON DELETE CASCADE,
    set_number INT NOT NULL,
    weight_kg NUMERIC(8,2) NOT NULL DEFAULT 0,
    reps INT NOT NULL,
    completed BOOLEAN NOT NULL DEFAULT false
);
CREATE INDEX IF NOT EXISTS workouts_user_created_idx ON tracking.workouts(user_id, created_at DESC);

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

CREATE SCHEMA IF NOT EXISTS recommendations;
CREATE TABLE IF NOT EXISTS recommendations.recommendations (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    type VARCHAR(80) NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE SCHEMA IF NOT EXISTS notifications;
CREATE TABLE IF NOT EXISTS notifications.notifications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    type VARCHAR(120) NOT NULL,
    message TEXT NOT NULL,
    read BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE SCHEMA IF NOT EXISTS files;
CREATE TABLE IF NOT EXISTS files.files (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    object_key TEXT NOT NULL,
    content_type VARCHAR(120) NOT NULL,
    public_url TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE SCHEMA IF NOT EXISTS audit;
CREATE TABLE IF NOT EXISTS audit.audit_log (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    action VARCHAR(120) NOT NULL,
    resource VARCHAR(120) NOT NULL,
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
