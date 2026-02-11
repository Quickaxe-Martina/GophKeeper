package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/Quickaxe-Martina/GophKeeper/internal/logger"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/auth"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/model"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/service"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/storage"
	"go.uber.org/zap"
)

// Register handles user registration
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	err := h.service.Register(r.Context(), req.Username, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrEmptyCredentials) {
			http.Error(w, service.ErrEmptyCredentials.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, storage.ErrUserExists) {
			http.Error(w, "User already exists", http.StatusConflict)
			return
		}
		logger.Log.Error("registration failed", zap.Error(err))
		http.Error(w, "Registration failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully"})
}

// Login handles user authentication
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	user, err := h.service.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrEmptyCredentials) {
			http.Error(w, service.ErrEmptyCredentials.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	tokenExp := time.Hour * time.Duration(h.cfg.TokenExp)
	token, err := auth.BuildJWTString(h.cfg.SecretKey, tokenExp, user.ID)
	if err != nil {
		logger.Log.Error("token generation failed", zap.Error(err))
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(model.AuthResponse{Token: token})
}
