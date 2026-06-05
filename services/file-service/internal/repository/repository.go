package repository

import (
	"context"

	"fittrack/services/file-service/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) Save(ctx context.Context, f model.FileObject) (*model.FileObject, error) {
	err := r.db.QueryRow(ctx, `INSERT INTO files (user_id,object_key,content_type,public_url) VALUES ($1,$2,$3,$4) RETURNING id,user_id,object_key,content_type,public_url`, f.UserID, f.ObjectKey, f.ContentType, f.PublicURL).Scan(&f.ID, &f.UserID, &f.ObjectKey, &f.ContentType, &f.PublicURL)
	return &f, err
}
