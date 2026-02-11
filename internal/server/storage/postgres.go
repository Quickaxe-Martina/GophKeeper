package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Quickaxe-Martina/GophKeeper/internal/server/config"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// PostgresStorage implements Storage interface using PostgreSQL
type PostgresStorage struct {
	DB *sql.DB
}

// NewPostgresStorage creates a new PostgreSQL storage
func NewPostgresStorage(cfg *config.Config) (*PostgresStorage, error) {
	db, err := sql.Open("pgx", cfg.DatabaseDsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	if err := runMigrations(db, cfg.MigrationsPath); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return &PostgresStorage{DB: db}, nil
}

// CreateUser creates a new user
func (s *PostgresStorage) CreateUser(ctx context.Context, username, passwordHash string) (User, error) {
	var user User
	query := `
        INSERT INTO users (username, password_hash, created_at)
        VALUES ($1, $2, $3)
        RETURNING id, username, password_hash, created_at
    `
	err := s.DB.QueryRowContext(ctx, query, username, passwordHash, time.Now()).
		Scan(&user.ID, &user.Username, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, ErrUserExists
		}
		return User{}, err
	}
	return user, nil
}

// GetUserByUsername retrieves a user by username
func (s *PostgresStorage) GetUserByUsername(ctx context.Context, username string) (User, error) {
	var user User
	query := `SELECT id, username, password_hash, created_at FROM users WHERE username = $1`
	err := s.DB.QueryRowContext(ctx, query, username).
		Scan(&user.ID, &user.Username, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	return user, nil
}

// GetUserByID retrieves a user by ID
func (s *PostgresStorage) GetUserByID(ctx context.Context, id int) (User, error) {
	var user User
	query := `SELECT id, username, password_hash, created_at FROM users WHERE id = $1`
	err := s.DB.QueryRowContext(ctx, query, id).
		Scan(&user.ID, &user.Username, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	return user, nil
}

// CreateData creates a new data item
func (s *PostgresStorage) CreateData(ctx context.Context, item DataItem) error {
	if item.ID == "" {
		item.ID = uuid.New().String()
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now()
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = time.Now()
	}

	query := `
		INSERT INTO data_items (id, user_id, data_type, name, data, metadata, created_at, updated_at, deleted)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := s.DB.ExecContext(ctx, query,
		item.ID, item.UserID, item.DataType, item.Name, item.Data, item.Metadata,
		item.CreatedAt, item.UpdatedAt, item.Deleted)
	return err
}

// GetData retrieves a data item by ID
func (s *PostgresStorage) GetData(ctx context.Context, id string, userID int) (DataItem, error) {
	var item DataItem
	query := `
		SELECT id, user_id, data_type, name, data, metadata, created_at, updated_at, deleted
		FROM data_items
		WHERE id = $1 AND user_id = $2 AND deleted = false
	`
	err := s.DB.QueryRowContext(ctx, query, id, userID).
		Scan(&item.ID, &item.UserID, &item.DataType, &item.Name, &item.Data,
			&item.Metadata, &item.CreatedAt, &item.UpdatedAt, &item.Deleted)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DataItem{}, ErrDataNotFound
		}
		return DataItem{}, err
	}
	return item, nil
}

// ListData lists all data items for a user
func (s *PostgresStorage) ListData(ctx context.Context, userID int) ([]DataItem, error) {
	query := `
		SELECT id, user_id, data_type, name, data, metadata, created_at, updated_at, deleted
		FROM data_items
		WHERE user_id = $1 AND deleted = false
		ORDER BY updated_at DESC
	`
	rows, err := s.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []DataItem
	for rows.Next() {
		var item DataItem
		if err := rows.Scan(&item.ID, &item.UserID, &item.DataType, &item.Name,
			&item.Data, &item.Metadata, &item.CreatedAt, &item.UpdatedAt, &item.Deleted); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// UpdateData updates a data item
func (s *PostgresStorage) UpdateData(ctx context.Context, item DataItem) error {
	item.UpdatedAt = time.Now()
	query := `
		UPDATE data_items
		SET name = $1, data = $2, metadata = $3, updated_at = $4
		WHERE id = $5 AND user_id = $6 AND deleted = false
	`
	result, err := s.DB.ExecContext(ctx, query,
		item.Name, item.Data, item.Metadata, item.UpdatedAt, item.ID, item.UserID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrDataNotFound
	}
	return nil
}

// DeleteData soft-deletes a data item
func (s *PostgresStorage) DeleteData(ctx context.Context, id string, userID int) error {
	query := `
		UPDATE data_items
		SET deleted = true, updated_at = $1
		WHERE id = $2 AND user_id = $3
	`
	result, err := s.DB.ExecContext(ctx, query, time.Now(), id, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrDataNotFound
	}
	return nil
}

// GetDataSince retrieves data items updated since a given time
func (s *PostgresStorage) GetDataSince(ctx context.Context, userID int, since time.Time) ([]DataItem, error) {
	query := `
		SELECT id, user_id, data_type, name, data, metadata, created_at, updated_at, deleted
		FROM data_items
		WHERE user_id = $1 AND updated_at > $2
		ORDER BY updated_at DESC
	`
	rows, err := s.DB.QueryContext(ctx, query, userID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []DataItem
	for rows.Next() {
		var item DataItem
		if err := rows.Scan(&item.ID, &item.UserID, &item.DataType, &item.Name,
			&item.Data, &item.Metadata, &item.CreatedAt, &item.UpdatedAt, &item.Deleted); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// Ping checks database connectivity
func (s *PostgresStorage) Ping(ctx context.Context) error {
	return s.DB.PingContext(ctx)
}

// Close closes database connection
func (s *PostgresStorage) Close() error {
	return s.DB.Close()
}
