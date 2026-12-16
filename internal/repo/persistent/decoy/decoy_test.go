package decoy_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/skudra-go/ant/migrate"

	persistdecoy "github.com/m7medvision/falsefloor/internal/repo/persistent/decoy"
	decoyseed "github.com/m7medvision/falsefloor/internal/seed/decoy"
	decoyusecase "github.com/m7medvision/falsefloor/internal/usecase/decoy"
	decoycommand "github.com/m7medvision/falsefloor/internal/usecase/decoy/command"
	decoyquery "github.com/m7medvision/falsefloor/internal/usecase/decoy/query"
	"github.com/m7medvision/falsefloor/pkg/antdb"
)

func TestSeedIsIdempotentAndDecoyDoesNotTouchStaff(t *testing.T) {
	t.Parallel()

	db, err := antdb.Open(t.Context(), filepath.Join(t.TempDir(), "fort.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(db.Close)

	if err = migrate.Up(t.Context(), db.App(), migrate.Config{Dir: migrationsDir(t)}); err != nil {
		t.Fatal(err)
	}

	repo := persistdecoy.NewRepo(db)
	uc := decoyusecase.New(decoyusecase.Deps{Reader: repo, Writer: repo})

	if err = decoyseed.Run(t.Context(), uc); err != nil {
		t.Fatal(err)
	}

	if err = decoyseed.Run(t.Context(), uc); err != nil {
		t.Fatal(err)
	}

	users, err := repo.Users(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	config, err := repo.Config(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	legacy, err := repo.LegacyStaff(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(users) != 3 || len(config) != 6 || len(legacy) != 3 {
		t.Fatalf("users %d config %d legacy %d", len(users), len(config), len(legacy))
	}

	if _, err = uc.Commands.Login.Handle(t.Context(), decoycommand.Login{
		Username:  "root",
		ClientIP:  "203.0.113.10",
		UserAgent: "scanner/1.0",
	}); err != nil {
		t.Fatal(err)
	}

	if _, err = uc.Queries.Users.Handle(t.Context(), decoyquery.ListUsers{ClientIP: "203.0.113.10"}); err != nil {
		t.Fatal(err)
	}

	var hits int
	if err = db.App().DB().QueryRowContext(t.Context(), `SELECT count(*) FROM decoy_hits`).Scan(&hits); err != nil {
		t.Fatal(err)
	}

	if hits != 2 {
		t.Fatalf("hits %d", hits)
	}

	var loginUsername, loginIP string
	if err = db.App().DB().QueryRowContext(t.Context(),
		`SELECT json_extract(doc, '$.username'), json_extract(doc, '$.client_ip') FROM decoy_hits WHERE json_extract(doc, '$.endpoint') = 'login'`).
		Scan(&loginUsername, &loginIP); err != nil {
		t.Fatal(err)
	}

	if loginUsername != "root" || loginIP != "203.0.113.10" {
		t.Fatalf("%s %s", loginUsername, loginIP)
	}

	var staffCount int
	if err = db.App().DB().QueryRowContext(t.Context(), `SELECT count(*) FROM staff`).Scan(&staffCount); err != nil {
		t.Fatal(err)
	}

	if staffCount != 0 {
		t.Fatalf("staff count %d", staffCount)
	}
}

func migrationsDir(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, "internal", "app", "migrations")
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}

		dir = parent
	}
}
