package app

import (
	"context"
	"net/http"
	"time"

	"fittrack/pkg/db"
	"fittrack/pkg/event"
	"fittrack/pkg/httpx"
	"fittrack/pkg/logx"
	"fittrack/pkg/middleware"
	"fittrack/pkg/server"
	"fittrack/services/workout-tracking-service/internal/config"
	"fittrack/services/workout-tracking-service/internal/handler"
	"fittrack/services/workout-tracking-service/internal/repository"
	"fittrack/services/workout-tracking-service/internal/service"
)

const name = "workout-tracking-service"

func Run() error {
	cfg := config.Load()
	logger := logx.New(name)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	h := handler.New(service.New(repository.New(pool), event.LogPublisher{Logger: logger}, cfg))
	auth := middleware.JWT(cfg.JWTSecret)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", httpx.Health(name))
	mux.HandleFunc("GET /ready", httpx.Health(name))
	mux.HandleFunc("GET /live", httpx.Health(name))
	mux.HandleFunc("GET /metrics", httpx.Metrics(name))
	mux.Handle("POST /api/v1/workouts", auth(http.HandlerFunc(h.Create)))
	mux.Handle("GET /api/v1/workouts", auth(http.HandlerFunc(h.List)))
	mux.Handle("GET /api/v1/workouts/{id}", auth(http.HandlerFunc(h.Get)))
	mux.Handle("POST /api/v1/workouts/{id}/complete", auth(http.HandlerFunc(h.Complete)))
	return server.RunHTTP(":"+cfg.HTTPPort, mux, logger)
}
