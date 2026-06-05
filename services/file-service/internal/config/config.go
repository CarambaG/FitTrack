package config

import "os"

type Config struct{ HTTPPort, DatabaseURL, JWTSecret, Bucket string }

func Load() Config {
	return Config{HTTPPort: env("HTTP_PORT", "8089"), DatabaseURL: env("DATABASE_URL", "postgres://fittrack:fittrack@localhost:5432/fittrack?sslmode=disable&search_path=files"), JWTSecret: env("JWT_SECRET", "local-dev-secret"), Bucket: env("S3_BUCKET", "fittrack")}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
