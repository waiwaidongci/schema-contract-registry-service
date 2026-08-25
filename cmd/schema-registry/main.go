package main

import (
	"context"
	"errors"
	"github.com/example/schema-registry-service/internal/adapter"
	"github.com/example/schema-registry-service/internal/application"
	"github.com/example/schema-registry-service/internal/config"
	"github.com/example/schema-registry-service/internal/domain"
	httpapi "github.com/example/schema-registry-service/internal/http"
	"github.com/example/schema-registry-service/internal/observability"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load("configs/config.yaml")
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
	logger := observability.NewLogger()
	repo := adapter.NewMemoryRepository()
	svc := application.NewService(repo, repo, domain.JSONComparator{})
	handler := httpapi.NewHandler(svc)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.Recover(httpapi.Timeout(handler.Routes(), 15*time.Second)), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		logger.Info("schema registry started", map[string]any{"addr": cfg.HTTPAddr})
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped", err, nil)
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.ShutdownSeconds)*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", err, nil)
	}
	logger.Info("schema registry stopped", nil)
	_ = os.Stdout
}
