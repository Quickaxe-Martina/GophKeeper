package config

import (
	"log"

	"github.com/caarlos0/env/v11"
)

// LoadEnv parses environment variables
func LoadEnv(cfg *Config) {
	err := env.Parse(cfg)
	if err != nil {
		log.Fatal(err)
	}
}
