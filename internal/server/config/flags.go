package config

import "flag"

// ParseFlags parses command-line flags
func ParseFlags(cfg *Config) {
	flag.StringVar(&cfg.RunAddr, "a", cfg.RunAddr, "address and port to run server")
	flag.StringVar(&cfg.DatabaseDsn, "d", cfg.DatabaseDsn, "database DSN")
	flag.StringVar(&cfg.MigrationsPath, "m", cfg.MigrationsPath, "migrations path")
	flag.StringVar(&cfg.SecretKey, "s", cfg.SecretKey, "JWT secret key")
	flag.IntVar(&cfg.TokenExp, "t", cfg.TokenExp, "token expiration in hours")
	flag.StringVar(&cfg.EncryptionKey, "e", cfg.EncryptionKey, "32-byte encryption key")
	flag.Parse()
}
