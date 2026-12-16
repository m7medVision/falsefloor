package config

import (
	"fmt"
	"net"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	App    App
	HTTP   HTTP
	Log    Log
	SQLite SQLite
	Docs   Docs
}

type App struct {
	Name    string `env:"APP_NAME" envDefault:"falsefloor"`
	Version string `env:"APP_VERSION" envDefault:"1.0.0"`
}

type HTTP struct {
	Host string `env:"HTTP_HOST" envDefault:"127.0.0.1"`
	Port string `env:"HTTP_PORT" envDefault:"8080"`
}

func (h HTTP) Addr() string {
	return net.JoinHostPort(h.Host, h.Port)
}

type Log struct {
	Level string `env:"LOG_LEVEL" envDefault:"info"`
}

type SQLite struct {
	Path string `env:"SQLITE_PATH" envDefault:"data/fort.db"`
}

type Docs struct {
	Enabled bool `env:"DOCS_ENABLED" envDefault:"true"`
}

func NewConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return cfg, nil
}
