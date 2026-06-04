package repository

import (
	"context"

	"fittrack/services/notification-service/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, n model.Notification) (*model.Notification, error) {
	err := r.db.QueryRow(ctx, `INSERT INTO notifications (user_id,type,message) VALUES ($1,$2,$3) RETURNING id,user_id,type,message,read`, n.UserID, n.Type, n.Message).Scan(&n.ID, &n.UserID, &n.Type, &n.Message, &n.Read)
	return &n, err
}

func (r *Repository) List(ctx context.Context, userID int64) ([]model.Notification, error) {
	rows, err := r.db.Query(ctx, `SELECT id,user_id,type,message,read FROM notifications WHERE user_id=$1 ORDER BY id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.Notification{}
	for rows.Next() {
		var n model.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Message, &n.Read); err != nil {
			return nil, err
		}
		items = append(items, n)
	}
	return items, rows.Err()
}
