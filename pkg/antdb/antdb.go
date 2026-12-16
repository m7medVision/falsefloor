package antdb

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/skudra-go/ant"
	"github.com/skudra-go/ant/dialect/sqlite"
	_ "modernc.org/sqlite"

	"github.com/m7medvision/falsefloor/internal/repo/persistent/models"
)

type DB struct {
	db *models.AppDB
}

func DSN(path string) string {
	return "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
}

func Open(ctx context.Context, path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("antdb - Open - MkdirAll: %w", err)
	}

	db, err := ant.Open[models.AppDB](ctx, sqlite.Dialect, DSN(path))
	if err != nil {
		return nil, fmt.Errorf("antdb - Open - ant.Open: %w", err)
	}

	if _, err = db.DB().ExecContext(ctx, "PRAGMA journal_mode=WAL"); err != nil {
		_ = db.DB().Close()

		return nil, fmt.Errorf("antdb - Open - journal_mode: %w", err)
	}

	return &DB{db: db}, nil
}

func (d *DB) Close() {
	if d.db != nil {
		_ = d.db.DB().Close()
	}
}

func (d *DB) App() *models.AppDB {
	return d.db
}
