package repository

import (
	"context"
	"fmt"

	"fittrack/services/exercise-service/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, f model.Filter) ([]model.Exercise, error) {
	query := `SELECT id, name, muscle_group, equipment, difficulty, technique, contraindications
		FROM exercises
		WHERE ($1='' OR muscle_group=$1) AND ($2='' OR equipment=$2) AND ($3='' OR difficulty=$3)
		ORDER BY name`
	rows, err := r.db.Query(ctx, query, f.MuscleGroup, f.Equipment, f.Difficulty)
	if err != nil {
		return nil, fmt.Errorf("list exercises: %w", err)
	}
	defer rows.Close()
	items := []model.Exercise{}
	for rows.Next() {
		var item model.Exercise
		if err := rows.Scan(&item.ID, &item.Name, &item.MuscleGroup, &item.Equipment, &item.Difficulty, &item.Technique, &item.Contraindications); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
