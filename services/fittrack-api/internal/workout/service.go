package workout

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidWorkoutInput = errors.New("invalid workout input")

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) Create(ctx context.Context, userID int64, req CreateWorkoutRequest) (*Workout, error) {
	req.Title = strings.TrimSpace(req.Title)

	if req.Title == "" {
		return nil, fmt.Errorf("%w: title is required", ErrInvalidWorkoutInput)
	}

	if len(req.Exercises) == 0 {
		return nil, fmt.Errorf("%w: at least one exercise is required", ErrInvalidWorkoutInput)
	}

	for i := range req.Exercises {
		req.Exercises[i].ExerciseName = strings.TrimSpace(req.Exercises[i].ExerciseName)
		req.Exercises[i].MuscleGroup = strings.TrimSpace(req.Exercises[i].MuscleGroup)

		if req.Exercises[i].ExerciseName == "" {
			return nil, fmt.Errorf("%w: exercise name is required", ErrInvalidWorkoutInput)
		}

		if req.Exercises[i].MuscleGroup == "" {
			return nil, fmt.Errorf("%w: muscle group is required", ErrInvalidWorkoutInput)
		}

		if req.Exercises[i].Position <= 0 {
			req.Exercises[i].Position = i + 1
		}

		if len(req.Exercises[i].Sets) == 0 {
			return nil, fmt.Errorf("%w: at least one set is required", ErrInvalidWorkoutInput)
		}

		for j := range req.Exercises[i].Sets {
			if req.Exercises[i].Sets[j].SetNumber <= 0 {
				req.Exercises[i].Sets[j].SetNumber = j + 1
			}

			if req.Exercises[i].Sets[j].Reps <= 0 {
				return nil, fmt.Errorf("%w: reps must be greater than zero", ErrInvalidWorkoutInput)
			}

			if req.Exercises[i].Sets[j].WeightKG < 0 {
				return nil, fmt.Errorf("%w: weight cannot be negative", ErrInvalidWorkoutInput)
			}
		}
	}

	return s.repository.Create(ctx, userID, req)
}

func (s *Service) FindAllByUserID(ctx context.Context, userID int64) ([]Workout, error) {
	return s.repository.FindAllByUserID(ctx, userID)
}

func (s *Service) FindByID(ctx context.Context, userID int64, workoutID int64) (*Workout, error) {
	return s.repository.FindByID(ctx, userID, workoutID)
}
