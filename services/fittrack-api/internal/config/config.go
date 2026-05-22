package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort string

	JWTSecret string
	JWTTTL    time.Duration

	PostgresHost     string
	PostgresPort     string
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string
	PostgresSSLMode  string

	DBMaxConns        int32
	DBMinConns        int32
	DBMaxConnLifetime time.Duration
	DBMaxConnIdleTime time.Duration
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	jwtTTL, err := getEnvAsDuration("JWT_TTL", 24*time.Hour)
	if err != nil {
		return nil, err
	}

	dbMaxConns, err := getEnvAsInt("DB_MAX_CONNS", 10)
	if err != nil {
		return nil, err
	}

	dbMinConns, err := getEnvAsInt("DB_MIN_CONNS", 2)
	if err != nil {
		return nil, err
	}

	dbMaxConnLifetime, err := getEnvAsDuration("DB_MAX_CONN_LIFETIME", time.Hour)
	if err != nil {
		return nil, err
	}

	dbMaxConnIdleTime, err := getEnvAsDuration("DB_MAX_CONN_IDLE_TIME", 30*time.Minute)
	if err != nil {
		return nil, err
	}

	return &Config{
		HTTPPort: getEnv("HTTP_PORT", "8080"),

		JWTSecret: getEnv("JWT_SECRET", "dev-secret"),
		JWTTTL:    jwtTTL,

		PostgresHost:     getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnv("POSTGRES_PORT", "5432"),
		PostgresUser:     getEnv("POSTGRES_USER", "fittrack"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD", "fittrack"),
		PostgresDB:       getEnv("POSTGRES_DB", "fittrack"),
		PostgresSSLMode:  getEnv("POSTGRES_SSLMODE", "disable"),

		DBMaxConns:        int32(dbMaxConns),
		DBMinConns:        int32(dbMinConns),
		DBMaxConnLifetime: dbMaxConnLifetime,
		DBMaxConnIdleTime: dbMaxConnIdleTime,
	}, nil
}

func (c *Config) DatabaseURL() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.PostgresUser,
		c.PostgresPassword,
		c.PostgresHost,
		c.PostgresPort,
		c.PostgresDB,
		c.PostgresSSLMode,
	)
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func getEnvAsInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	result, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid env value %s: %w", key, err)
	}

	return result, nil
}

func getEnvAsDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	result, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid env value %s: %w", key, err)
	}

	return result, nil
}
