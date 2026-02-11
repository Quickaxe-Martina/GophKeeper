package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Quickaxe-Martina/GophKeeper/internal/logger"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/model"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/storage"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// CreateData handles creating new data
func (h *Handler) CreateData(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req model.CreateDataRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := h.service.CreateData(r.Context(), userID, req); err != nil {
		logger.Log.Error("create data failed", zap.Error(err))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "Data created successfully"})
}

// ListData handles listing all data for a user
func (h *Handler) ListData(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	items, err := h.service.ListData(r.Context(), userID)
	if err != nil {
		logger.Log.Error("list data failed", zap.Error(err))
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

// GetData handles retrieving a specific data item
func (h *Handler) GetData(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id := chi.URLParam(r, "id")

	item, err := h.service.GetData(r.Context(), id, userID)
	if err != nil {
		logger.Log.Error("get data failed", zap.Error(err))
		if errors.Is(err, storage.ErrDataNotFound) {
			http.Error(w, "Data not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(item)
}

// UpdateData handles updating a data item
func (h *Handler) UpdateData(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id := chi.URLParam(r, "id")

	var req model.UpdateDataRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := h.service.UpdateData(r.Context(), id, userID, req); err != nil {
		logger.Log.Error("update data failed", zap.Error(err))
		if errors.Is(err, storage.ErrDataNotFound) {
			http.Error(w, "Data not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Update failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "Data updated successfully"})
}

// DeleteData handles deleting a data item
func (h *Handler) DeleteData(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id := chi.URLParam(r, "id")

	if err := h.service.DeleteData(r.Context(), id, userID); err != nil {
		logger.Log.Error("delete data failed", zap.Error(err))
		if errors.Is(err, storage.ErrDataNotFound) {
			http.Error(w, "Data not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Delete failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "Data deleted successfully"})
}

// SyncData handles data synchronization
func (h *Handler) SyncData(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req model.SyncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	items, err := h.service.ListDataSince(r.Context(), userID, req)
	if err != nil {
		logger.Log.Error("sync failed", zap.Error(err))
		http.Error(w, "Sync failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(model.SyncResponse{Data: items})
}
