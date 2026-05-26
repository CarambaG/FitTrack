package config

import (
	"os"
	"time"
)

type Config struct {
	HTTPPort    string
	GRPCPort    string
	DatabaseURL string
	JWTSecret   string
	AccessTTL   time.Duration
	RefreshTTL  time.Duration
}

func Load() Config {
	return Config{
		HTTPPort:    env("HTTP_PORT", "8081"),
		GRPCPort:    env("GRPC_PORT", "9081"),
		DatabaseURL: env("DATABASE_URL", "postgres://fittrack:fittrack@localhost:5432/fittrack?sslmode=disable&search_path=auth"),
		JWTSecret:   env("JWT_SECRET", "local-dev-secret"),
		AccessTTL:   15 * time.Minute,
		RefreshTTL:  720 * time.Hour,
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
