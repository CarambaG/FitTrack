package repository

import (
	"context"

	"fittrack/services/audit-service/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) Save(ctx context.Context, a model.AuditRecord) (*model.AuditRecord, error) {
	err := r.db.QueryRow(ctx, `INSERT INTO audit_log (user_id,action,resource,metadata) VALUES ($1,$2,$3,$4) RETURNING id,user_id,action,resource,metadata`, a.UserID, a.Action, a.Resource, a.Metadata).Scan(&a.ID, &a.UserID, &a.Action, &a.Resource, &a.Metadata)
	return &a, err
}
