package main

import (
	"os"
	"path/filepath"

	"github.com/skudra-go/ant/dialect/sqlite"
	"github.com/skudra-go/ant/migrate"
	_ "modernc.org/sqlite"

	"honeypot_golang/internal/honeypot/bait"
)

func main() {
	path := os.Getenv("BAIT_PATH")
	if path == "" {
		path = filepath.Join("data", "bait.db")
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	migrate.Main[bait.DB](sqlite.Dialect, migrate.Config{
		DSN: bait.DSN(path),
		Dir: filepath.Join("migrations", "bait"),
	})
}
