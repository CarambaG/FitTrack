package service

import (
	"context"
	"errors"
	"strings"

	"fittrack/services/user-profile-service/internal/model"
	"fittrack/services/user-profile-service/internal/repository"
)

var ErrInvalidProfile = errors.New("invalid profile")

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Save(ctx context.Context, p model.Profile) (*model.Profile, error) {
	p.Name = strings.TrimSpace(p.Name)
	if p.UserID == 0 || p.Name == "" || p.Age < 13 || p.HeightCM <= 0 || p.WeightKG <= 0 {
		return nil, ErrInvalidProfile
	}
	return s.repo.Upsert(ctx, p)
}

func (s *Service) Get(ctx context.Context, userID int64) (*model.Profile, error) {
	return s.repo.Get(ctx, userID)
}
