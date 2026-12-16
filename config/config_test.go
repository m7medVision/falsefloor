package config_test

import (
	"testing"

	"github.com/m7medvision/falsefloor/config"
)

func TestNewConfigDefaults(t *testing.T) {
	t.Setenv("APP_NAME", "")
	t.Setenv("APP_VERSION", "")
	t.Setenv("HTTP_HOST", "")
	t.Setenv("HTTP_PORT", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("SQLITE_PATH", "")
	t.Setenv("DOCS_ENABLED", "")

	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatal(err)
	}

	if cfg.App.Name != "falsefloor" || cfg.App.Version != "1.0.0" {
		t.Fatalf("app %+v", cfg.App)
	}

	if cfg.HTTP.Addr() != "127.0.0.1:8080" {
		t.Fatalf("addr %s", cfg.HTTP.Addr())
	}

	if cfg.Log.Level != "info" || cfg.SQLite.Path != "data/fort.db" || !cfg.Docs.Enabled {
		t.Fatalf("config %+v", cfg)
	}
}

func TestNewConfigReadsEnv(t *testing.T) {
	t.Setenv("HTTP_HOST", "0.0.0.0")
	t.Setenv("HTTP_PORT", "9000")
	t.Setenv("SQLITE_PATH", "/tmp/board.db")
	t.Setenv("DOCS_ENABLED", "false")

	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatal(err)
	}

	if cfg.HTTP.Addr() != "0.0.0.0:9000" || cfg.SQLite.Path != "/tmp/board.db" || cfg.Docs.Enabled {
		t.Fatalf("config %+v", cfg)
	}
}
