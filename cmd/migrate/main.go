package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/skudra-go/ant/dialect/sqlite"
	"github.com/skudra-go/ant/migrate"

	"github.com/m7medvision/falsefloor/config"
	"github.com/m7medvision/falsefloor/internal/repo/persistent/models"
	"github.com/m7medvision/falsefloor/pkg/antdb"
)

const _migrationsDir = "internal/app/migrations"

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err = os.MkdirAll(filepath.Dir(cfg.SQLite.Path), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	migrate.Main[models.AppDB](sqlite.Dialect, migrate.Config{
		Dir: _migrationsDir,
		DSN: antdb.DSN(cfg.SQLite.Path),
	})
}
