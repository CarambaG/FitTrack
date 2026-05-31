package service

import (
	"context"
	"errors"
	"strings"

	"fittrack/services/workout-plan-service/internal/model"
	"fittrack/services/workout-plan-service/internal/repository"
)

var ErrInvalidPlan = errors.New("invalid plan")

type Service struct{ repo *repository.Repository }

func New(repo *repository.Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, p model.Plan) (*model.Plan, error) {
	if strings.TrimSpace(p.Title) == "" || p.UserID == 0 || p.DaysPerWeek <= 0 {
		return nil, ErrInvalidPlan
	}
	return s.repo.Create(ctx, p)
}
