package model

type Stats struct {
	UserID         int64   `json:"user_id"`
	WorkoutCount   int     `json:"workout_count"`
	TotalVolume    float64 `json:"total_volume"`
	CompletedSets  int     `json:"completed_sets"`
	CompletedReps  int     `json:"completed_reps"`
	PlanCompletion float64 `json:"plan_completion_percent"`
	LastEventID    string  `json:"last_event_id"`
}
