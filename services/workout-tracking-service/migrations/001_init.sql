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
