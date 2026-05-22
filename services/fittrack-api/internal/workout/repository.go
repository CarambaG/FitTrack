package workout

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrWorkoutNotFound = errors.New("workout not found")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(ctx context.Context, userID int64, req CreateWorkoutRequest) (*Workout, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	workoutQuery := `
		INSERT INTO workouts (user_id, title)
		VALUES ($1, $2)
		RETURNING id, user_id, title, status, started_at, finished_at, created_at
	`

	var createdWorkout Workout

	err = tx.QueryRow(ctx, workoutQuery, userID, req.Title).Scan(
		&createdWorkout.ID,
		&createdWorkout.UserID,
		&createdWorkout.Title,
		&createdWorkout.Status,
		&createdWorkout.StartedAt,
		&createdWorkout.FinishedAt,
		&createdWorkout.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("create workout: %w", err)
	}

	for _, exerciseReq := range req.Exercises {
		exerciseQuery := `
			INSERT INTO workout_exercises (workout_id, exercise_name, muscle_group, position)
			VALUES ($1, $2, $3, $4)
			RETURNING id, workout_id, exercise_name, muscle_group, position
		`

		var createdExercise WorkoutExercise

		err = tx.QueryRow(
			ctx,
			exerciseQuery,
			createdWorkout.ID,
			exerciseReq.ExerciseName,
			exerciseReq.MuscleGroup,
			exerciseReq.Position,
		).Scan(
			&createdExercise.ID,
			&createdExercise.WorkoutID,
			&createdExercise.ExerciseName,
			&createdExercise.MuscleGroup,
			&createdExercise.Position,
		)

		if err != nil {
			return nil, fmt.Errorf("create workout exercise: %w", err)
		}

		for _, setReq := range exerciseReq.Sets {
			setQuery := `
				INSERT INTO workout_sets (workout_exercise_id, set_number, weight_kg, reps)
				VALUES ($1, $2, $3, $4)
				RETURNING id, workout_exercise_id, set_number, weight_kg, reps, completed
			`

			var createdSet WorkoutSet

			err = tx.QueryRow(
				ctx,
				setQuery,
				createdExercise.ID,
				setReq.SetNumber,
				setReq.WeightKG,
				setReq.Reps,
			).Scan(
				&createdSet.ID,
				&createdSet.WorkoutExerciseID,
				&createdSet.SetNumber,
				&createdSet.WeightKG,
				&createdSet.Reps,
				&createdSet.Completed,
			)

			if err != nil {
				return nil, fmt.Errorf("create workout set: %w", err)
			}

			createdExercise.Sets = append(createdExercise.Sets, createdSet)
		}

		createdWorkout.Exercises = append(createdWorkout.Exercises, createdExercise)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	return &createdWorkout, nil
}

func (r *Repository) FindAllByUserID(ctx context.Context, userID int64) ([]Workout, error) {
	query := `
		SELECT id, user_id, title, status, started_at, finished_at, created_at
		FROM workouts
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("find workouts by user id: %w", err)
	}
	defer rows.Close()

	workouts := make([]Workout, 0)

	for rows.Next() {
		var workout Workout

		err := rows.Scan(
			&workout.ID,
			&workout.UserID,
			&workout.Title,
			&workout.Status,
			&workout.StartedAt,
			&workout.FinishedAt,
			&workout.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan workout: %w", err)
		}

		workouts = append(workouts, workout)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate workouts: %w", err)
	}

	return workouts, nil
}

func (r *Repository) FindByID(ctx context.Context, userID int64, workoutID int64) (*Workout, error) {
	workoutQuery := `
		SELECT id, user_id, title, status, started_at, finished_at, created_at
		FROM workouts
		WHERE id = $1 AND user_id = $2
	`

	var result Workout

	err := r.db.QueryRow(ctx, workoutQuery, workoutID, userID).Scan(
		&result.ID,
		&result.UserID,
		&result.Title,
		&result.Status,
		&result.StartedAt,
		&result.FinishedAt,
		&result.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkoutNotFound
		}

		return nil, fmt.Errorf("find workout by id: %w", err)
	}

	exercises, err := r.findExercisesByWorkoutID(ctx, result.ID)
	if err != nil {
		return nil, err
	}

	result.Exercises = exercises

	return &result, nil
}

func (r *Repository) findExercisesByWorkoutID(ctx context.Context, workoutID int64) ([]WorkoutExercise, error) {
	query := `
		SELECT id, workout_id, exercise_name, muscle_group, position
		FROM workout_exercises
		WHERE workout_id = $1
		ORDER BY position ASC, id ASC
	`

	rows, err := r.db.Query(ctx, query, workoutID)
	if err != nil {
		return nil, fmt.Errorf("find workout exercises: %w", err)
	}
	defer rows.Close()

	exercises := make([]WorkoutExercise, 0)

	for rows.Next() {
		var exercise WorkoutExercise

		err := rows.Scan(
			&exercise.ID,
			&exercise.WorkoutID,
			&exercise.ExerciseName,
			&exercise.MuscleGroup,
			&exercise.Position,
		)
		if err != nil {
			return nil, fmt.Errorf("scan workout exercise: %w", err)
		}

		sets, err := r.findSetsByWorkoutExerciseID(ctx, exercise.ID)
		if err != nil {
			return nil, err
		}

		exercise.Sets = sets
		exercises = append(exercises, exercise)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate workout exercises: %w", err)
	}

	return exercises, nil
}

func (r *Repository) findSetsByWorkoutExerciseID(ctx context.Context, workoutExerciseID int64) ([]WorkoutSet, error) {
	query := `
		SELECT id, workout_exercise_id, set_number, weight_kg, reps, completed
		FROM workout_sets
		WHERE workout_exercise_id = $1
		ORDER BY set_number ASC, id ASC
	`

	rows, err := r.db.Query(ctx, query, workoutExerciseID)
	if err != nil {
		return nil, fmt.Errorf("find workout sets: %w", err)
	}
	defer rows.Close()

	sets := make([]WorkoutSet, 0)

	for rows.Next() {
		var set WorkoutSet

		err := rows.Scan(
			&set.ID,
			&set.WorkoutExerciseID,
			&set.SetNumber,
			&set.WeightKG,
			&set.Reps,
			&set.Completed,
		)
		if err != nil {
			return nil, fmt.Errorf("scan workout set: %w", err)
		}

		sets = append(sets, set)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate workout sets: %w", err)
	}

	return sets, nil
}
