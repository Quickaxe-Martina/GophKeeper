package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Quickaxe-Martina/GophKeeper/internal/logger"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/config"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/handler"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/service"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/storage"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/tools"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

var (
	buildVersion string
	buildDate    string
	buildCommit  string
)

func printBuildInfo() {
	version := buildVersion
	if version == "" {
		version = "N/A"
	}

	date := buildDate
	if date == "" {
		date = "N/A"
	}

	commit := buildCommit
	if commit == "" {
		commit = "N/A"
	}

	fmt.Printf("Build version: %s\n", version)
	fmt.Printf("Build date: %s\n", date)
	fmt.Printf("Build commit: %s\n", commit)
}

func setupSignalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
		syscall.SIGQUIT,
		syscall.SIGINT,
	)
}

func setupRouter(cfg *config.Config, store storage.Storage, keeperService *service.KeeperService) *chi.Mux {
	r := chi.NewRouter()
	h := handler.NewHandler(cfg, store, keeperService)

	r.Use(logger.RequestLogger)
	r.Use(handler.GzipMiddleware)

	r.Route("/api/auth", func(r chi.Router) {
		r.Post("/register", h.Register)
		r.Post("/login", h.Login)
	})

	r.Route("/api/data", func(r chi.Router) {
		r.Use(h.AuthMiddleware)
		r.Post("/", h.CreateData)
		r.Get("/", h.ListData)
		r.Get("/{id}", h.GetData)
		r.Put("/{id}", h.UpdateData)
		r.Delete("/{id}", h.DeleteData)
	})

	r.Route("/api/sync", func(r chi.Router) {
		r.Use(h.AuthMiddleware)
		r.Post("/", h.SyncData)
	})

	r.Get("/ping", h.Ping)

	return r
}

func main() {
	printBuildInfo()
	mainCtx, stop := setupSignalContext()
	defer stop()

	if err := logger.Initialize("info"); err != nil {
		log.Panic(err)
	}

	cfg := config.NewConfig()
	if err := cfg.Validate(); err != nil {
		logger.Log.Fatal("config validation error", zap.Error(err))
	}

	store, err := storage.NewStorage(cfg)
	if err != nil {
		logger.Log.Fatal("storage init error", zap.Error(err))
	}

	keeperService, err := service.NewKeeperService(store, cfg)
	if err != nil {
		logger.Log.Fatal("service init error", zap.Error(err))
	}

	r := setupRouter(cfg, store, keeperService)

	httpServer := tools.SetupServer(mainCtx, cfg, r)

	tools.RunServer(mainCtx, cfg, httpServer, store)
}
