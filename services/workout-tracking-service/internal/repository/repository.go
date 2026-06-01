package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fittrack/services/workout-tracking-service/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrWorkoutNotFound = errors.New("workout not found")

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, userID int64, req model.CreateWorkoutRequest) (*model.Workout, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var workout model.Workout
	err = tx.QueryRow(ctx, `INSERT INTO workouts (user_id,title,status,started_at) VALUES ($1,$2,'in_progress',NOW())
		RETURNING id,user_id,title,status,started_at,finished_at,created_at`, userID, req.Title).Scan(
		&workout.ID, &workout.UserID, &workout.Title, &workout.Status, &workout.StartedAt, &workout.FinishedAt, &workout.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create workout: %w", err)
	}

	for i, ex := range req.Exercises {
		if ex.Position == 0 {
			ex.Position = i + 1
		}
		var created model.Exercise
		err = tx.QueryRow(ctx, `INSERT INTO workout_exercises (workout_id,exercise_id,exercise_name,position) VALUES ($1,$2,$3,$4)
			RETURNING id,workout_id,exercise_id,exercise_name,position`, workout.ID, ex.ExerciseID, ex.ExerciseName, ex.Position).Scan(
			&created.ID, &created.WorkoutID, &created.ExerciseID, &created.ExerciseName, &created.Position,
		)
		if err != nil {
			return nil, fmt.Errorf("create exercise: %w", err)
		}
		for j, set := range ex.Sets {
			if set.SetNumber == 0 {
				set.SetNumber = j + 1
			}
			var createdSet model.Set
			err = tx.QueryRow(ctx, `INSERT INTO workout_sets (workout_exercise_id,set_number,weight_kg,reps,completed) VALUES ($1,$2,$3,$4,$5)
				RETURNING id,workout_exercise_id,set_number,weight_kg,reps,completed`, created.ID, set.SetNumber, set.WeightKG, set.Reps, set.Completed).Scan(
				&createdSet.ID, &createdSet.ExerciseID, &createdSet.SetNumber, &createdSet.WeightKG, &createdSet.Reps, &createdSet.Completed,
			)
			if err != nil {
				return nil, fmt.Errorf("create set: %w", err)
			}
			created.Sets = append(created.Sets, createdSet)
		}
		workout.Exercises = append(workout.Exercises, created)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &workout, nil
}

func (r *Repository) List(ctx context.Context, userID int64) ([]model.Workout, error) {
	rows, err := r.db.Query(ctx, `SELECT id,user_id,title,status,started_at,finished_at,created_at FROM workouts WHERE user_id=$1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.Workout{}
	for rows.Next() {
		var w model.Workout
		if err := rows.Scan(&w.ID, &w.UserID, &w.Title, &w.Status, &w.StartedAt, &w.FinishedAt, &w.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, w)
	}
	return items, rows.Err()
}

func (r *Repository) Get(ctx context.Context, userID int64, workoutID int64) (*model.Workout, error) {
	var w model.Workout
	err := r.db.QueryRow(ctx, `SELECT id,user_id,title,status,started_at,finished_at,created_at FROM workouts WHERE id=$1 AND user_id=$2`, workoutID, userID).Scan(
		&w.ID, &w.UserID, &w.Title, &w.Status, &w.StartedAt, &w.FinishedAt, &w.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrWorkoutNotFound
	}
	if err != nil {
		return nil, err
	}
	exercises, err := r.exercises(ctx, w.ID)
	if err != nil {
		return nil, err
	}
	w.Exercises = exercises
	return &w, nil
}

func (r *Repository) Complete(ctx context.Context, userID int64, workoutID int64) (*model.CompletionStats, error) {
	tag, err := r.db.Exec(ctx, `UPDATE workouts SET status='completed', finished_at=NOW() WHERE id=$1 AND user_id=$2 AND status <> 'completed'`, workoutID, userID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		if _, err := r.Get(ctx, userID, workoutID); err != nil {
			return nil, err
		}
	}
	stats := model.CompletionStats{WorkoutID: workoutID}
	err = r.db.QueryRow(ctx, `SELECT COALESCE(SUM(weight_kg*reps),0), COUNT(*), COALESCE(SUM(reps),0)
		FROM workout_sets ws JOIN workout_exercises we ON we.id=ws.workout_exercise_id
		WHERE we.workout_id=$1 AND ws.completed=true`, workoutID).Scan(&stats.TotalVolume, &stats.CompletedSets, &stats.CompletedReps)
	return &stats, err
}

func (r *Repository) exercises(ctx context.Context, workoutID int64) ([]model.Exercise, error) {
	rows, err := r.db.Query(ctx, `SELECT id,workout_id,exercise_id,exercise_name,position FROM workout_exercises WHERE workout_id=$1 ORDER BY position`, workoutID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.Exercise{}
	for rows.Next() {
		var ex model.Exercise
		if err := rows.Scan(&ex.ID, &ex.WorkoutID, &ex.ExerciseID, &ex.ExerciseName, &ex.Position); err != nil {
			return nil, err
		}
		sets, err := r.sets(ctx, ex.ID)
		if err != nil {
			return nil, err
		}
		ex.Sets = sets
		items = append(items, ex)
	}
	return items, rows.Err()
}

func (r *Repository) sets(ctx context.Context, exerciseID int64) ([]model.Set, error) {
	rows, err := r.db.Query(ctx, `SELECT id,workout_exercise_id,set_number,weight_kg,reps,completed FROM workout_sets WHERE workout_exercise_id=$1 ORDER BY set_number`, exerciseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.Set{}
	for rows.Next() {
		var set model.Set
		if err := rows.Scan(&set.ID, &set.ExerciseID, &set.SetNumber, &set.WeightKG, &set.Reps, &set.Completed); err != nil {
			return nil, err
		}
		items = append(items, set)
	}
	return items, rows.Err()
}

func Now() time.Time {
	return time.Now().UTC()
}
