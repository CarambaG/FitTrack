package model

import "time"

type Workout struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Title      string     `json:"title"`
	Status     string     `json:"status"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	CreatedAt  time.Time  `json:"created_at"`
	Exercises  []Exercise `json:"exercises,omitempty"`
}

type Exercise struct {
	ID           int64  `json:"id"`
	WorkoutID    int64  `json:"workout_id"`
	ExerciseID   int64  `json:"exercise_id"`
	ExerciseName string `json:"exercise_name"`
	Position     int    `json:"position"`
	Sets         []Set  `json:"sets,omitempty"`
}

type Set struct {
	ID         int64   `json:"id"`
	ExerciseID int64   `json:"workout_exercise_id"`
	SetNumber  int     `json:"set_number"`
	WeightKG   float64 `json:"weight_kg"`
	Reps       int     `json:"reps"`
	Completed  bool    `json:"completed"`
}

type CreateWorkoutRequest struct {
	Title     string           `json:"title"`
	Exercises []CreateExercise `json:"exercises"`
}

type CreateExercise struct {
	ExerciseID   int64       `json:"exercise_id"`
	ExerciseName string      `json:"exercise_name"`
	Position     int         `json:"position"`
	Sets         []CreateSet `json:"sets"`
}

type CreateSet struct {
	SetNumber int     `json:"set_number"`
	WeightKG  float64 `json:"weight_kg"`
	Reps      int     `json:"reps"`
	Completed bool    `json:"completed"`
}

type CompletionStats struct {
	WorkoutID     int64   `json:"workout_id"`
	TotalVolume   float64 `json:"total_volume"`
	CompletedSets int     `json:"completed_sets"`
	CompletedReps int     `json:"completed_reps"`
}
