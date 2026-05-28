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
	"fittrack/services/user-profile-service/internal/config"
	"fittrack/services/user-profile-service/internal/handler"
	"fittrack/services/user-profile-service/internal/repository"
	"fittrack/services/user-profile-service/internal/service"
)

const name = "user-profile-service"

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
	mux.Handle("GET /api/v1/profiles/me", middleware.JWT(cfg.JWTSecret)(http.HandlerFunc(h.Me)))
	mux.Handle("PUT /api/v1/profiles/me", middleware.JWT(cfg.JWTSecret)(http.HandlerFunc(h.SaveMe)))
	return server.RunHTTP(":"+cfg.HTTPPort, mux, logger)
}
