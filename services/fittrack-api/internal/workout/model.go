package workout

import "time"

type Workout struct {
	ID         int64             `json:"id"`
	UserID     int64             `json:"user_id"`
	Title      string            `json:"title"`
	Status     string            `json:"status"`
	StartedAt  *time.Time        `json:"started_at"`
	FinishedAt *time.Time        `json:"finished_at"`
	CreatedAt  time.Time         `json:"created_at"`
	Exercises  []WorkoutExercise `json:"exercises"`
}

type WorkoutExercise struct {
	ID           int64        `json:"id"`
	WorkoutID    int64        `json:"workout_id"`
	ExerciseName string       `json:"exercise_name"`
	MuscleGroup  string       `json:"muscle_group"`
	Position     int          `json:"position"`
	Sets         []WorkoutSet `json:"sets"`
}

type WorkoutSet struct {
	ID                int64   `json:"id"`
	WorkoutExerciseID int64   `json:"workout_exercise_id"`
	SetNumber         int     `json:"set_number"`
	WeightKG          float64 `json:"weight_kg"`
	Reps              int     `json:"reps"`
	Completed         bool    `json:"completed"`
}

type CreateWorkoutRequest struct {
	Title     string                         `json:"title"`
	Exercises []CreateWorkoutExerciseRequest `json:"exercises"`
}

type CreateWorkoutExerciseRequest struct {
	ExerciseName string                    `json:"exercise_name"`
	MuscleGroup  string                    `json:"muscle_group"`
	Position     int                       `json:"position"`
	Sets         []CreateWorkoutSetRequest `json:"sets"`
}

type CreateWorkoutSetRequest struct {
	SetNumber int     `json:"set_number"`
	WeightKG  float64 `json:"weight_kg"`
	Reps      int     `json:"reps"`
}
