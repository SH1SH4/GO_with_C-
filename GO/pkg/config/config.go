package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type (
	// Config -.
	Config struct {
		// App  App
		HTTP HTTP
		Log  Log
		DB   DB
		GRPC GRPC
	}

	// // App -.
	// App struct {
	// 	Name    string `env:"APP_NAME,required"`
	// 	Version string `env:"APP_VERSION,required"`
	// }

	// HTTP -.
	HTTP struct {
		Port string `env:"HTTP_PORT,required"`
		// UsePreforkMode bool   `env:"HTTP_USE_PREFORK_MODE" envDefault:"false"`
	}

	// Log -.
	Log struct {
		Level string `env:"LOG_LEVEL,required"`
	}

	// PG -.
	DB struct {
		// PoolMax int    `env:"PG_POOL_MAX,required"`
		Type string `env:"DB_Type,required"`
		URL  string `env:"DB_URL,required"`
	}

	// GRPC -.
	GRPC struct {
		Port string `env:"GRPC_PORT,required"`
	}
)

// NewConfig returns app config.
func NewConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return cfg, nil
}
