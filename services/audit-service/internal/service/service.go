package service

import (
	"context"

	"fittrack/services/audit-service/internal/model"
	"fittrack/services/audit-service/internal/repository"
)

type Service struct{ repo *repository.Repository }

func New(repo *repository.Repository) *Service { return &Service{repo: repo} }

func (s *Service) Save(ctx context.Context, record model.AuditRecord) (*model.AuditRecord, error) {
	return s.repo.Save(ctx, record)
}
