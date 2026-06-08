package service

import (
	"testing"

	"fittrack/services/workout-tracking-service/internal/config"
	"fittrack/services/workout-tracking-service/internal/model"
)

func TestCreateValidation(t *testing.T) {
	svc := New(nil, nil, testConfig())
	if _, err := svc.Create(t.Context(), 1, model.CreateWorkoutRequest{}); err != ErrInvalidWorkout {
		t.Fatalf("expected invalid workout, got %v", err)
	}
}

func testConfig() config.Config {
	return config.Config{}
}
