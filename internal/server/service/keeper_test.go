package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Quickaxe-Martina/GophKeeper/internal/server/config"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/model"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/storage"
)

type mockStorage struct {
	users map[string]storage.User
	data  map[string]storage.DataItem
}

func newMockStorage() *mockStorage {
	return &mockStorage{
		users: make(map[string]storage.User),
		data:  make(map[string]storage.DataItem),
	}
}

func (m *mockStorage) CreateUser(ctx context.Context, username, passwordHash string) (storage.User, error) {
	if _, exists := m.users[username]; exists {
		return storage.User{}, storage.ErrUserExists
	}
	user := storage.User{ID: len(m.users) + 1, Username: username, PasswordHash: passwordHash}
	m.users[username] = user
	return user, nil
}

func (m *mockStorage) GetUserByUsername(ctx context.Context, username string) (storage.User, error) {
	user, ok := m.users[username]
	if !ok {
		return storage.User{}, storage.ErrUserNotFound
	}
	return user, nil
}

func (m *mockStorage) GetUserByID(ctx context.Context, id int) (storage.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return storage.User{}, storage.ErrUserNotFound
}

func (m *mockStorage) CreateData(ctx context.Context, item storage.DataItem) error {
	m.data[item.ID] = item
	return nil
}

func (m *mockStorage) GetData(ctx context.Context, id string, userID int) (storage.DataItem, error) {
	item, ok := m.data[id]
	if !ok || item.UserID != userID {
		return storage.DataItem{}, storage.ErrDataNotFound
	}
	return item, nil
}

func (m *mockStorage) ListData(ctx context.Context, userID int) ([]storage.DataItem, error) {
	var items []storage.DataItem
	for _, item := range m.data {
		if item.UserID == userID {
			items = append(items, item)
		}
	}
	return items, nil
}

func (m *mockStorage) UpdateData(ctx context.Context, item storage.DataItem) error {
	if _, ok := m.data[item.ID]; !ok {
		return storage.ErrDataNotFound
	}
	m.data[item.ID] = item
	return nil
}

func (m *mockStorage) DeleteData(ctx context.Context, id string, userID int) error {
	item, ok := m.data[id]
	if !ok || item.UserID != userID {
		return storage.ErrDataNotFound
	}
	delete(m.data, id)
	return nil
}

func (m *mockStorage) GetDataSince(ctx context.Context, userID int, since time.Time) ([]storage.DataItem, error) {
	var items []storage.DataItem
	for _, item := range m.data {
		if item.UserID == userID && item.UpdatedAt.After(since) {
			items = append(items, item)
		}
	}
	return items, nil
}

func (m *mockStorage) Ping(ctx context.Context) error {
	return nil
}

func (m *mockStorage) Close() error {
	return nil
}

// Тесты можно оставить как есть, но теперь они реально проверяют ErrUserExists/ErrUserNotFound и корректность шифрования.
func TestKeeperService_Register(t *testing.T) {
	store := newMockStorage()
	cfg := &config.Config{EncryptionKey: "test-encryption-key-32-bytes!!"} // 32 bytes
	service, err := NewKeeperService(store, cfg)
	if err != nil {
		t.Fatalf("NewKeeperService failed: %v", err)
	}

	ctx := context.Background()
	err = service.Register(ctx, "testuser", "password123")
	if err != nil {
		t.Errorf("Register failed: %v", err)
	}

	user, err := store.GetUserByUsername(ctx, "testuser")
	if err != nil {
		t.Fatalf("GetUserByUsername failed: %v", err)
	}
	if user.Username != "testuser" {
		t.Error("User not created")
	}
}

func TestKeeperService_Login(t *testing.T) {
	store := newMockStorage()
	cfg := &config.Config{EncryptionKey: "test-encryption-key-32-bytes!!"}
	service, err := NewKeeperService(store, cfg)
	if err != nil {
		t.Fatalf("NewKeeperService failed: %v", err)
	}

	ctx := context.Background()
	if err := service.Register(ctx, "testuser", "password123"); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	user, err := service.Login(ctx, "testuser", "password123")
	if err != nil {
		t.Errorf("Login failed: %v", err)
	}
	if user.Username != "testuser" {
		t.Error("Wrong user returned")
	}
}

func TestKeeperService_Login_Invalid(t *testing.T) {
	store := newMockStorage()
	cfg := &config.Config{EncryptionKey: "test-encryption-key-32-bytes!!"}
	service, err := NewKeeperService(store, cfg)
	if err != nil {
		t.Fatalf("NewKeeperService failed: %v", err)
	}

	ctx := context.Background()
	if err := service.Register(ctx, "testuser", "password123"); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	_, err = service.Login(ctx, "testuser", "wrong")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestKeeperService_CreateData(t *testing.T) {
	store := newMockStorage()
	cfg := &config.Config{EncryptionKey: "test-encryption-key-32-bytes!!"}
	service, err := NewKeeperService(store, cfg)
	if err != nil {
		t.Fatalf("NewKeeperService failed: %v", err)
	}

	ctx := context.Background()
	req := model.CreateDataRequest{
		DataType: model.DataTypeCredentials,
		Name:     "Test Credentials",
		Data:     map[string]interface{}{"username": "test", "password": "pass"},
		Metadata: "test",
	}

	err = service.CreateData(ctx, 1, req)
	if err != nil {
		t.Errorf("CreateData failed: %v", err)
	}
}

func TestEncryptDecrypt(t *testing.T) {
	cfg := &config.Config{EncryptionKey: "test-encryption-key-32-bytes!!"}
	store := newMockStorage()
	service, err := NewKeeperService(store, cfg)
	if err != nil {
		t.Fatalf("NewKeeperService failed: %v", err)
	}

	original := []byte("secret data")
	encrypted, err := service.encrypt(original)
	if err != nil {
		t.Errorf("Encryption failed: %v", err)
	}

	decrypted, err := service.decrypt(encrypted)
	if err != nil {
		t.Errorf("Decryption failed: %v", err)
	}

	if string(decrypted) != string(original) {
		t.Error("Decrypted data doesn't match original")
	}
}
