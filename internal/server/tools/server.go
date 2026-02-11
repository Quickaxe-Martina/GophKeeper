package tools

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/Quickaxe-Martina/GophKeeper/internal/logger"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/config"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/storage"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// SetupServer initializes HTTP server
func SetupServer(ctx context.Context, cfg *config.Config, r *chi.Mux) *http.Server {
	return &http.Server{
		Addr:    cfg.RunAddr,
		Handler: r,
		BaseContext: func(_ net.Listener) context.Context {
			return ctx
		},
	}
}

// RunServer starts HTTP server
func RunServer(
	ctx context.Context,
	cfg *config.Config,
	httpServer *http.Server,
	store storage.Storage,
) {
	go func() {
		logger.Log.Info("HTTP server started", zap.String("addr", cfg.RunAddr))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Error("server error", zap.Error(err))
		}
	}()

	<-ctx.Done()

	logger.Log.Info("shutdown signal received")
	timeout := time.Duration(cfg.ShutdownTimeout) * time.Second
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Log.Error("http server shutdown error", zap.Error(err))
	}
	if err := store.Close(); err != nil {
		logger.Log.Error("storage close error", zap.Error(err))
	}

	logger.Log.Info("graceful shutdown completed")
}
