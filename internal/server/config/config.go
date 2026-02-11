package config

import (
	"errors"
	"fmt"
)

// Config holds all configuration for the server
type Config struct {
	RunAddr         string `env:"SERVER_ADDRESS" json:"server_address"`
	DatabaseDsn     string `env:"DATABASE_DSN" json:"database_dsn"`
	MigrationsPath  string `env:"MIGRATIONS_PATH" json:"migrations_path"`
	SecretKey       string `env:"SECRET_KEY" json:"secret_key"`
	TokenExp        int    `env:"TOKEN_EXP" json:"token_exp"`
	ShutdownTimeout int    `env:"SHUTDOWN_TIMEOUT" json:"shutdown_timeout"`
	EncryptionKey   string `env:"ENCRYPTION_KEY" json:"encryption_key"`
}

// NewConfig creates a new Config.
func NewConfig() *Config {
	cfg := &Config{
		RunAddr:         ":8080",
		DatabaseDsn:     "",
		MigrationsPath:  "./migrations",
		SecretKey:       "",
		TokenExp:        24,
		ShutdownTimeout: 10,
		EncryptionKey:   "",
	}

	LoadEnv(cfg)
	ParseFlags(cfg)

	return cfg
}

// Validate performs basic config validation.
func (c *Config) Validate() error {
	if c.DatabaseDsn == "" {
		return errors.New("DATABASE_DSN is required")
	}
	if len(c.SecretKey) == 0 {
		return errors.New("SECRET_KEY is required")
	}
	if len(c.EncryptionKey) != 32 {
		return fmt.Errorf("ENCRYPTION_KEY must be exactly 32 bytes, got %d", len(c.EncryptionKey))
	}
	if c.TokenExp <= 0 {
		return errors.New("TOKEN_EXP must be positive")
	}
	if c.ShutdownTimeout <= 0 {
		return errors.New("SHUTDOWN_TIMEOUT must be positive")
	}
	return nil
}
