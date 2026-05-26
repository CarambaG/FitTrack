package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fittrack/pkg/authgrpc"
	"fittrack/pkg/db"
	"fittrack/pkg/httpx"
	"fittrack/pkg/logx"
	"fittrack/pkg/middleware"
	"fittrack/services/auth-service/internal/config"
	"fittrack/services/auth-service/internal/handler"
	"fittrack/services/auth-service/internal/repository"
	"fittrack/services/auth-service/internal/service"
	"google.golang.org/grpc"
)

const name = "auth-service"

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

	authService := service.New(repository.New(pool), cfg)
	h := handler.New(authService)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", httpx.Health(name))
	mux.HandleFunc("GET /ready", httpx.Health(name))
	mux.HandleFunc("GET /live", httpx.Health(name))
	mux.HandleFunc("GET /metrics", httpx.Metrics(name))
	mux.HandleFunc("POST /api/v1/auth/register", h.Register)
	mux.HandleFunc("POST /api/v1/auth/login", h.Login)

	server := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      middleware.Chain(mux, middleware.Logger(logger), middleware.RequestID, middleware.CORS),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	grpcServer := grpc.NewServer()
	authgrpc.RegisterAuthServiceServer(grpcServer, handler.NewGRPC(authService))
	return serve(server, grpcServer, ":"+cfg.GRPCPort, logger.Info)
}

func serve(server *http.Server, grpcServer *grpc.Server, grpcAddr string, log func(string, ...any)) error {
	errs := make(chan error, 1)
	go func() {
		log("http server started", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errs <- err
		}
	}()
	go func() {
		listener, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			errs <- err
			return
		}
		log("grpc server started", "addr", grpcAddr)
		if err := grpcServer.Serve(listener); err != nil {
			errs <- err
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	select {
	case err := <-errs:
		return err
	case <-stop:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		grpcServer.GracefulStop()
		if err := server.Shutdown(ctx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	}
}
