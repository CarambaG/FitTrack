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
	"fittrack/services/recommendation-service/internal/config"
	"fittrack/services/recommendation-service/internal/handler"
	"fittrack/services/recommendation-service/internal/repository"
	"fittrack/services/recommendation-service/internal/service"
)

const name = "recommendation-service"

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
	auth := middleware.JWT(cfg.JWTSecret)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", httpx.Health(name))
	mux.HandleFunc("GET /ready", httpx.Health(name))
	mux.HandleFunc("GET /live", httpx.Health(name))
	mux.HandleFunc("GET /metrics", httpx.Metrics(name))
	mux.Handle("POST /api/v1/recommendations/generate", auth(http.HandlerFunc(h.Generate)))
	mux.Handle("GET /api/v1/recommendations", auth(http.HandlerFunc(h.List)))
	return server.RunHTTP(":"+cfg.HTTPPort, mux, logger)
}
