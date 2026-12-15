package main

import (
	"os"
	"path/filepath"

	"github.com/skudra-go/ant/dialect/sqlite"
	"github.com/skudra-go/ant/migrate"
	_ "modernc.org/sqlite"

	"github.com/m7medvision/falsefloor/internal/repo/staff/store"
)

func main() {
	path := os.Getenv("SQLITE_PATH")
	if path == "" {
		path = filepath.Join("data", "fort.db")
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	migrate.Main[store.DB](sqlite.Dialect, migrate.Config{DSN: store.DSN(path)})
}
