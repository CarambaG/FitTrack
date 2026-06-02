package repository

import (
	"context"

	"fittrack/pkg/event"
	"fittrack/services/progress-analytics-service/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) ApplyWorkoutCompleted(ctx context.Context, e event.Envelope) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `INSERT INTO processed_events (event_id,event_type) VALUES ($1,$2) ON CONFLICT DO NOTHING`, e.ID, e.Type)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	volume, _ := e.Payload["total_volume"].(float64)
	sets, _ := e.Payload["completed_sets"].(float64)
	reps, _ := e.Payload["completed_reps"].(float64)
	_, err = tx.Exec(ctx, `INSERT INTO user_stats (user_id,workout_count,total_volume,completed_sets,completed_reps,last_event_id)
		VALUES ($1,1,$2,$3,$4,$5)
		ON CONFLICT (user_id) DO UPDATE SET workout_count=user_stats.workout_count+1,total_volume=user_stats.total_volume+$2,completed_sets=user_stats.completed_sets+$3,completed_reps=user_stats.completed_reps+$4,last_event_id=$5,updated_at=NOW()`,
		e.UserID, volume, int(sets), int(reps), e.ID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repository) Get(ctx context.Context, userID int64) (*model.Stats, error) {
	var s model.Stats
	err := r.db.QueryRow(ctx, `SELECT user_id,workout_count,total_volume,completed_sets,completed_reps,plan_completion_percent,last_event_id FROM user_stats WHERE user_id=$1`, userID).Scan(&s.UserID, &s.WorkoutCount, &s.TotalVolume, &s.CompletedSets, &s.CompletedReps, &s.PlanCompletion, &s.LastEventID)
	return &s, err
}
