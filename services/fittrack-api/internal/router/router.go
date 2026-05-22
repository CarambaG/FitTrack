package router

import (
	"net/http"

	"fittrack-api/internal/auth"
	"fittrack-api/internal/workout"
)

func NewRouter(
	authHandler *auth.Handler,
	authMiddleware *auth.Middleware,
	workoutHandler *workout.Handler,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"fittrack-api"}`))
	})

	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)

	mux.Handle(
		"GET /api/v1/me",
		authMiddleware.RequireAuth(http.HandlerFunc(authHandler.Me)),
	)

	mux.Handle(
		"POST /api/v1/workouts",
		authMiddleware.RequireAuth(http.HandlerFunc(workoutHandler.Create)),
	)

	mux.Handle(
		"GET /api/v1/workouts",
		authMiddleware.RequireAuth(http.HandlerFunc(workoutHandler.FindAllByUser)),
	)

	mux.Handle(
		"GET /api/v1/workouts/{id}",
		authMiddleware.RequireAuth(http.HandlerFunc(workoutHandler.FindByID)),
	)

	return mux
}
