package config

import "os"

type Config struct {
	HTTPPort          string
	JWTSecret         string
	AuthGRPCAddr      string
	AuthURL           string
	ProfileURL        string
	ExerciseURL       string
	PlanURL           string
	TrackingURL       string
	AnalyticsURL      string
	RecommendationURL string
	NotificationURL   string
	FileURL           string
	AuditURL          string
}

func Load() Config {
	return Config{
		HTTPPort:          env("HTTP_PORT", "8080"),
		JWTSecret:         env("JWT_SECRET", "local-dev-secret"),
		AuthGRPCAddr:      env("AUTH_GRPC_ADDR", "localhost:9081"),
		AuthURL:           env("AUTH_URL", "http://localhost:8081"),
		ProfileURL:        env("PROFILE_URL", "http://localhost:8082"),
		ExerciseURL:       env("EXERCISE_URL", "http://localhost:8083"),
		PlanURL:           env("PLAN_URL", "http://localhost:8084"),
		TrackingURL:       env("TRACKING_URL", "http://localhost:8085"),
		AnalyticsURL:      env("ANALYTICS_URL", "http://localhost:8086"),
		RecommendationURL: env("RECOMMENDATION_URL", "http://localhost:8087"),
		NotificationURL:   env("NOTIFICATION_URL", "http://localhost:8088"),
		FileURL:           env("FILE_URL", "http://localhost:8089"),
		AuditURL:          env("AUDIT_URL", "http://localhost:8090"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
