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
