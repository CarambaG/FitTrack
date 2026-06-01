package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"fittrack/pkg/event"
	"fittrack/services/workout-tracking-service/internal/config"
	"fittrack/services/workout-tracking-service/internal/model"
	"fittrack/services/workout-tracking-service/internal/repository"
)

var ErrInvalidWorkout = errors.New("invalid workout")

type Service struct {
	repo      *repository.Repository
	publisher event.Publisher
	cfg       config.Config
}

func New(repo *repository.Repository, publisher event.Publisher, cfg config.Config) *Service {
	return &Service{repo: repo, publisher: publisher, cfg: cfg}
}

func (s *Service) Create(ctx context.Context, userID int64, req model.CreateWorkoutRequest) (*model.Workout, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || len(req.Exercises) == 0 {
		return nil, ErrInvalidWorkout
	}
	for _, ex := range req.Exercises {
		if strings.TrimSpace(ex.ExerciseName) == "" || len(ex.Sets) == 0 {
			return nil, ErrInvalidWorkout
		}
		for _, set := range ex.Sets {
			if set.Reps <= 0 || set.WeightKG < 0 {
				return nil, ErrInvalidWorkout
			}
		}
	}
	return s.repo.Create(ctx, userID, req)
}

func (s *Service) List(ctx context.Context, userID int64) ([]model.Workout, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Get(ctx context.Context, userID int64, workoutID int64) (*model.Workout, error) {
	return s.repo.Get(ctx, userID, workoutID)
}

func (s *Service) Complete(ctx context.Context, userID int64, workoutID int64) (*model.CompletionStats, error) {
	stats, err := s.repo.Complete(ctx, userID, workoutID)
	if err != nil {
		return nil, err
	}
	envelope := event.New("workout.completed", userID, map[string]any{
		"workout_id":     stats.WorkoutID,
		"total_volume":   stats.TotalVolume,
		"completed_sets": stats.CompletedSets,
		"completed_reps": stats.CompletedReps,
	})
	if err := s.publisher.Publish(ctx, s.cfg.BrokerTopic, envelope); err != nil {
		return nil, fmt.Errorf("publish workout.completed: %w", err)
	}
	return stats, nil
}
