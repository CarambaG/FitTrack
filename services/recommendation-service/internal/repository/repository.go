package repository

import (
	"context"

	"fittrack/services/recommendation-service/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, rec model.Recommendation) (*model.Recommendation, error) {
	err := r.db.QueryRow(ctx, `INSERT INTO recommendations (user_id,type,message) VALUES ($1,$2,$3) RETURNING id,user_id,type,message`, rec.UserID, rec.Type, rec.Message).Scan(&rec.ID, &rec.UserID, &rec.Type, &rec.Message)
	return &rec, err
}

func (r *Repository) List(ctx context.Context, userID int64) ([]model.Recommendation, error) {
	rows, err := r.db.Query(ctx, `SELECT id,user_id,type,message FROM recommendations WHERE user_id=$1 ORDER BY id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.Recommendation{}
	for rows.Next() {
		var rec model.Recommendation
		if err := rows.Scan(&rec.ID, &rec.UserID, &rec.Type, &rec.Message); err != nil {
			return nil, err
		}
		items = append(items, rec)
	}
	return items, rows.Err()
}
