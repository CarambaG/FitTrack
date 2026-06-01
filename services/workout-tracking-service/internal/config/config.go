package config

import "os"

type Config struct {
	HTTPPort    string
	DatabaseURL string
	JWTSecret   string
	BrokerTopic string
}

func Load() Config {
	return Config{
		HTTPPort:    env("HTTP_PORT", "8085"),
		DatabaseURL: env("DATABASE_URL", "postgres://fittrack:fittrack@localhost:5432/fittrack?sslmode=disable&search_path=tracking"),
		JWTSecret:   env("JWT_SECRET", "local-dev-secret"),
		BrokerTopic: env("BROKER_TOPIC", "workout.completed"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
