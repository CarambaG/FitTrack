package service

import (
	"testing"

	"fittrack/services/auth-service/internal/config"
	"fittrack/services/auth-service/internal/model"
)

func TestRegisterValidation(t *testing.T) {
	if _, err := New(nil, testConfig()).Register(t.Context(), model.RegisterRequest{Email: "bad"}); err != ErrInvalidInput {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func testConfig() config.Config {
	return config.Config{JWTSecret: "test"}
}
