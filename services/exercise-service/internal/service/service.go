package service

import (
	"context"

	"fittrack/services/exercise-service/internal/model"
	"fittrack/services/exercise-service/internal/repository"
)

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, filter model.Filter) ([]model.Exercise, error) {
	return s.repo.List(ctx, filter)
}
