package storage

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Quickaxe-Martina/GophKeeper/internal/server/config"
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

func TestPostgresStorage_CreateUser(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN not set")
	}

	cfg := &config.Config{
		DatabaseDsn:    dsn,
		MigrationsPath: getMigrationsPath(t),
	}

	store, err := NewPostgresStorage(cfg)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	user, err := store.CreateUser(ctx, "testuser", "hashedpass")
	if err != nil {
		t.Errorf("CreateUser failed: %v", err)
	}

	if user.Username != "testuser" {
		t.Error("Wrong username")
	}
}

func TestPostgresStorage_CreateAndGetData(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN not set")
	}

	cfg := &config.Config{
		DatabaseDsn:    dsn,
		MigrationsPath: getMigrationsPath(t),
	}

	store, err := NewPostgresStorage(cfg)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	user, _ := store.CreateUser(ctx, "testuser2", "hashedpass")

	item := DataItem{
		ID:       "test-id",
		UserID:   user.ID,
		DataType: "credentials",
		Name:     "Test",
		Data:     []byte("encrypted"),
		Metadata: "meta",
	}

	err = store.CreateData(ctx, item)
	if err != nil {
		t.Errorf("CreateData failed: %v", err)
	}

	retrieved, err := store.GetData(ctx, "test-id", user.ID)
	if err != nil {
		t.Errorf("GetData failed: %v", err)
	}

	if retrieved.Name != "Test" {
		t.Error("Wrong data retrieved")
	}
}
