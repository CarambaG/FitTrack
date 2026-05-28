package repository

import (
	"context"
	"fmt"

	"fittrack/services/user-profile-service/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Upsert(ctx context.Context, p model.Profile) (*model.Profile, error) {
	query := `INSERT INTO profiles (user_id, name, age, height_cm, weight_kg, goal, level, equipment, limitations)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (user_id) DO UPDATE SET name=$2, age=$3, height_cm=$4, weight_kg=$5, goal=$6, level=$7, equipment=$8, limitations=$9, updated_at=NOW()
		RETURNING user_id, name, age, height_cm, weight_kg, goal, level, equipment, limitations`
	err := r.db.QueryRow(ctx, query, p.UserID, p.Name, p.Age, p.HeightCM, p.WeightKG, p.Goal, p.Level, p.Equipment, p.Limitations).Scan(
		&p.UserID, &p.Name, &p.Age, &p.HeightCM, &p.WeightKG, &p.Goal, &p.Level, &p.Equipment, &p.Limitations,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert profile: %w", err)
	}
	return &p, nil
}

func (r *Repository) Get(ctx context.Context, userID int64) (*model.Profile, error) {
	var p model.Profile
	err := r.db.QueryRow(ctx, `SELECT user_id, name, age, height_cm, weight_kg, goal, level, equipment, limitations FROM profiles WHERE user_id=$1`, userID).Scan(
		&p.UserID, &p.Name, &p.Age, &p.HeightCM, &p.WeightKG, &p.Goal, &p.Level, &p.Equipment, &p.Limitations,
	)
	if err != nil {
		return nil, fmt.Errorf("get profile: %w", err)
	}
	return &p, nil
}
