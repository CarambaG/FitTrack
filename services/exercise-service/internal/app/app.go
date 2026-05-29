package app

import (
	"context"
	"net/http"
	"time"

	"fittrack/pkg/db"
	"fittrack/pkg/httpx"
	"fittrack/pkg/logx"
	"fittrack/pkg/middleware"
	"fittrack/pkg/server"
	"fittrack/services/exercise-service/internal/config"
	"fittrack/services/exercise-service/internal/handler"
	"fittrack/services/exercise-service/internal/repository"
	"fittrack/services/exercise-service/internal/service"
)

const name = "exercise-service"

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

	h := handler.New(service.New(repository.New(pool)))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", httpx.Health(name))
	mux.HandleFunc("GET /ready", httpx.Health(name))
	mux.HandleFunc("GET /live", httpx.Health(name))
	mux.HandleFunc("GET /metrics", httpx.Metrics(name))
	mux.Handle("GET /api/v1/exercises", middleware.JWT(cfg.JWTSecret)(http.HandlerFunc(h.List)))
	return server.RunHTTP(":"+cfg.HTTPPort, mux, logger)
}
