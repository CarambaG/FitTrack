package service

import (
	"context"

	"fittrack/pkg/event"
	"fittrack/services/notification-service/internal/model"
	"fittrack/services/notification-service/internal/repository"
)

type Service struct{ repo *repository.Repository }

func New(repo *repository.Repository) *Service { return &Service{repo: repo} }

func (s *Service) HandleEvent(ctx context.Context, e event.Envelope) (*model.Notification, error) {
	message := "New FitTrack event: " + e.Type
	if e.Type == "workout.completed" {
		message = "Workout completed. Progress statistics are being updated."
	}
	return s.repo.Create(ctx, model.Notification{UserID: e.UserID, Type: e.Type, Message: message})
}

func (s *Service) List(ctx context.Context, userID int64) ([]model.Notification, error) {
	return s.repo.List(ctx, userID)
}
