package app

import (
	"net/http"
	"strings"
	"time"

	"fittrack/pkg/httpx"
	"fittrack/pkg/logx"
	"fittrack/pkg/middleware"
	"fittrack/pkg/server"
	"fittrack/services/api-gateway/internal/config"
	gatewayhandler "fittrack/services/api-gateway/internal/handler"
	"fittrack/services/api-gateway/internal/service"
)

const name = "api-gateway"

func Run() error {
	cfg := config.Load()
	logger := logx.New(name)
	authClient, err := service.NewAuthClient(cfg.AuthGRPCAddr)
	if err != nil {
		return err
	}
	defer authClient.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", httpx.Health(name))
	mux.HandleFunc("GET /ready", httpx.Health(name))
	mux.HandleFunc("GET /live", httpx.Health(name))
	mux.HandleFunc("GET /metrics", httpx.Metrics(name))

	registerProxy := func(pattern, target string, protected bool) error {
		proxy, err := service.Proxy(target)
		if err != nil {
			return err
		}
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set("X-Forwarded-Prefix", strings.TrimSuffix(pattern, "/"))
			proxy.ServeHTTP(w, r)
		})
		if protected {
			mux.Handle(pattern, gatewayhandler.GRPCAuth(authClient)(handler))
			return nil
		}
		mux.Handle(pattern, handler)
		return nil
	}

	routes := []struct {
		pattern   string
		target    string
		protected bool
	}{
		{"POST /api/v1/auth/register", cfg.AuthURL, false},
		{"POST /api/v1/auth/login", cfg.AuthURL, false},
		{"/api/v1/profiles/", cfg.ProfileURL, true},
		{"/api/v1/exercises", cfg.ExerciseURL, true},
		{"/api/v1/plans", cfg.PlanURL, true},
		{"/api/v1/workouts", cfg.TrackingURL, true},
		{"/api/v1/workouts/", cfg.TrackingURL, true},
		{"/api/v1/progress/", cfg.AnalyticsURL, true},
		{"/api/v1/recommendations", cfg.RecommendationURL, true},
		{"/api/v1/recommendations/", cfg.RecommendationURL, true},
		{"/api/v1/notifications", cfg.NotificationURL, true},
		{"/api/v1/files", cfg.FileURL, true},
		{"/api/v1/audit", cfg.AuditURL, true},
	}
	for _, route := range routes {
		if err := registerProxy(route.pattern, route.target, route.protected); err != nil {
			return err
		}
	}

	handler := middleware.Chain(mux, middleware.InMemoryRateLimit(120, time.Minute))
	return server.RunHTTP(":"+cfg.HTTPPort, handler, logger)
}
