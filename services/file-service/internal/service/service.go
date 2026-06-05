package service

import (
	"context"
	"strings"

	"fittrack/services/file-service/internal/config"
	"fittrack/services/file-service/internal/model"
	"fittrack/services/file-service/internal/repository"
)

type Service struct {
	repo *repository.Repository
	cfg  config.Config
}

func New(repo *repository.Repository, cfg config.Config) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) RegisterMetadata(ctx context.Context, f model.FileObject) (*model.FileObject, error) {
	if f.PublicURL == "" {
		f.PublicURL = "http://localhost:9000/" + s.cfg.Bucket + "/" + strings.TrimLeft(f.ObjectKey, "/")
	}
	return s.repo.Save(ctx, f)
}
