package service

import (
	"context"

	"fittrack/pkg/event"
	"fittrack/services/progress-analytics-service/internal/model"
	"fittrack/services/progress-analytics-service/internal/repository"
)

type Service struct{ repo *repository.Repository }

func New(repo *repository.Repository) *Service { return &Service{repo: repo} }

func (s *Service) HandleEvent(ctx context.Context, e event.Envelope) error {
	if e.Type != "workout.completed" {
		return nil
	}
	return s.repo.ApplyWorkoutCompleted(ctx, e)
}

func (s *Service) Get(ctx context.Context, userID int64) (*model.Stats, error) {
	return s.repo.Get(ctx, userID)
}
