package handler

import (
	"net/http"

	"github.com/Quickaxe-Martina/GophKeeper/internal/logger"
	"go.uber.org/zap"
)

// Ping checks database connectivity
func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	if err := h.store.Ping(r.Context()); err != nil {
		logger.Log.Error("db ping error", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
