package storage

import (
	"context"
	"errors"
	"time"

	"github.com/Quickaxe-Martina/GophKeeper/internal/server/config"
)

// Domain errors for storage.
var (
	// ErrUserExists user already exists
	ErrUserExists = errors.New("user already exists")

	// ErrUserNotFound user not found
	ErrUserNotFound = errors.New("user not found")

	// ErrDataNotFound data item not found
	ErrDataNotFound = errors.New("data not found")
)

// User represents a user in the system
type User struct {
	ID           int
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}

// DataItem represents encrypted data stored for a user
type DataItem struct {
	ID        string
	UserID    int
	DataType  string
	Name      string
	Data      []byte // encrypted JSON
	Metadata  string
	CreatedAt time.Time
	UpdatedAt time.Time
	Deleted   bool
}

// Storage interface defines methods for data persistence
type Storage interface {
	// User operations
	CreateUser(ctx context.Context, username, passwordHash string) (User, error)
	GetUserByUsername(ctx context.Context, username string) (User, error)
	GetUserByID(ctx context.Context, id int) (User, error)

	// Data operations
	CreateData(ctx context.Context, item DataItem) error
	GetData(ctx context.Context, id string, userID int) (DataItem, error)
	ListData(ctx context.Context, userID int) ([]DataItem, error)
	UpdateData(ctx context.Context, item DataItem) error
	DeleteData(ctx context.Context, id string, userID int) error
	GetDataSince(ctx context.Context, userID int, since time.Time) ([]DataItem, error)

	// System operations
	Ping(ctx context.Context) error
	Close() error
}

// NewStorage creates a new storage instance
func NewStorage(cfg *config.Config) (Storage, error) {
	if cfg.DatabaseDsn != "" {
		return NewPostgresStorage(cfg)
	}
	return nil, errors.New("database DSN is required")
}
