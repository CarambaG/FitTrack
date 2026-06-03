package service

import (
	"context"

	"fittrack/services/recommendation-service/internal/model"
	"fittrack/services/recommendation-service/internal/repository"
)

type Service struct{ repo *repository.Repository }

func New(repo *repository.Repository) *Service { return &Service{repo: repo} }

func (s *Service) Generate(ctx context.Context, userID int64, req model.GenerateRequest) (*model.Recommendation, error) {
	rec := model.Recommendation{UserID: userID, Type: "load"}
	if req.TotalVolume > 10000 {
		rec.Message = "Reduce load or add a rest day after high total volume."
	} else {
		rec.Message = "Increase working weight by 2.5 kg if technique remains stable."
	}
	return s.repo.Create(ctx, rec)
}

func (s *Service) List(ctx context.Context, userID int64) ([]model.Recommendation, error) {
	return s.repo.List(ctx, userID)
}
