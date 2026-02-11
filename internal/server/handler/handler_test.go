package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Quickaxe-Martina/GophKeeper/internal/logger"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/config"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/model"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/service"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/storage"
)

func getMigrationsPath(t *testing.T) string {
	t.Helper()

	// узнаем путь до этого файла теста
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("cannot get caller info")
	}

	// поднимаемся до корня репозитория:
	// internal/server/handler/handler_test.go -> internal/server/handler -> internal/server -> internal -> корень
	repoRoot := filepath.Clean(
		filepath.Join(filepath.Dir(thisFile), "..", "..", ".."),
	)

	migPath := filepath.Join(repoRoot, "migrations")
	return migPath
}

func newRealHandler(t *testing.T) *Handler {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN not set, skipping handler tests with real storage")
	}

	cfg := config.NewConfig()
	cfg.DatabaseDsn = dsn
	cfg.MigrationsPath = getMigrationsPath(t)

	if err := logger.Initialize("info"); err != nil {
		t.Fatalf("logger init failed: %v", err)
	}

	store, err := storage.NewStorage(cfg)
	if err != nil {
		t.Fatalf("storage init failed: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	keeper, err := service.NewKeeperService(store, cfg)
	if err != nil {
		panic(err)
	}
	h := NewHandler(cfg, store, keeper)
	return h
}

func TestRegisterAndLogin_WithRealStorage(t *testing.T) {
	h := newRealHandler(t)

	// 1. Регистрация
	regBody, _ := json.Marshal(model.RegisterRequest{
		Username: "test_handler_user",
		Password: "test_password",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(regBody))
	w := httptest.NewRecorder()

	h.Register(w, req)

	if w.Code != http.StatusCreated && w.Code != http.StatusConflict {
		t.Fatalf("register: expected 201 or 409, got %d, body=%s", w.Code, w.Body.String())
	}

	// 2. Логин
	loginBody, _ := json.Marshal(model.LoginRequest{
		Username: "test_handler_user",
		Password: "test_password",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(loginBody))
	w = httptest.NewRecorder()

	h.Login(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("login: expected 200, got %d, body=%s", w.Code, w.Body.String())
	}

	var resp model.AuthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("login: failed to decode response: %v, body=%s", err, w.Body.String())
	}
	if resp.Token == "" {
		t.Fatalf("login: empty token in response")
	}
}
