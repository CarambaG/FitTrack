package repository

import (
	"context"

	"fittrack/services/workout-plan-service/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, p model.Plan) (*model.Plan, error) {
	err := r.db.QueryRow(ctx, `INSERT INTO plans (user_id,title,goal,days_per_week) VALUES ($1,$2,$3,$4) RETURNING id,user_id,title,goal,days_per_week`, p.UserID, p.Title, p.Goal, p.DaysPerWeek).Scan(&p.ID, &p.UserID, &p.Title, &p.Goal, &p.DaysPerWeek)
	return &p, err
}
