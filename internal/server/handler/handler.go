package handler

import (
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/config"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/service"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/storage"
)

// Handler contains all HTTP handlers
type Handler struct {
	cfg     *config.Config
	store   storage.Storage
	service *service.KeeperService
}

// NewHandler creates a new Handler
func NewHandler(cfg *config.Config, store storage.Storage, service *service.KeeperService) *Handler {
	return &Handler{
		cfg:     cfg,
		store:   store,
		service: service,
	}
}
