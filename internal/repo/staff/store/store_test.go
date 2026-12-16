package store_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/skudra-go/ant/migrate"

	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
	entitycommand "github.com/m7medvision/falsefloor/internal/entity/staff/command"
	"github.com/m7medvision/falsefloor/internal/repo/staff/store"
	seed "github.com/m7medvision/falsefloor/internal/seed/staff"
)

func TestCreateKeepsApostropheAndSeed(t *testing.T) {
	db, ctx := open(t)
	if err := seed.Ensure(ctx, db); err != nil {
		t.Fatal(err)
	}
	person, err := entitycommand.New("Ada's clerk", "Guide", "Lobby")
	if err != nil {
		t.Fatal(err)
	}
	person, err = db.Create(ctx, person)
	if err != nil {
		t.Fatal(err)
	}
	got, err := db.Get(ctx, person.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Ada's clerk" {
		t.Fatalf("name %s", got.Name)
	}
	people, err := db.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, item := range people {
		names[item.Name] = true
	}
	for _, name := range []string{"Ada North", "Ben West", "Cy East", "Ada's clerk"} {
		if !names[name] {
			t.Fatalf("missing %s", name)
		}
	}
}

func TestSecondSaveConflicts(t *testing.T) {
	db, ctx := open(t)
	person, err := entitycommand.New("Ada North", "Clerk", "Front desk")
	if err != nil {
		t.Fatal(err)
	}
	person, err = db.Create(ctx, person)
	if err != nil {
		t.Fatal(err)
	}
	loaded := person.Version
	first := person
	first.Role = "Guide"
	first, err = db.Save(ctx, first, loaded)
	if err != nil {
		t.Fatal(err)
	}
	second := person
	second.Role = "Keeper"
	_, err = db.Save(ctx, second, loaded)
	if err != entity.ErrConflict {
		t.Fatalf("got %v", err)
	}
	got, err := db.Get(ctx, person.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Role != "Guide" || got.Version != first.Version {
		t.Fatalf("%+v", got)
	}
}

func TestEnsureTwiceKeepsEdit(t *testing.T) {
	db, ctx := open(t)
	if err := seed.Ensure(ctx, db); err != nil {
		t.Fatal(err)
	}
	person, err := db.Load(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	person.Role = "Changed"
	if _, err := db.Save(ctx, person, person.Version); err != nil {
		t.Fatal(err)
	}
	if err := seed.Ensure(ctx, db); err != nil {
		t.Fatal(err)
	}
	got, err := db.Get(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Role != "Changed" {
		t.Fatalf("role %s", got.Role)
	}
	people, err := db.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(people) != 3 {
		t.Fatalf("count %d", len(people))
	}
}

func TestUpTwiceKeepsRows(t *testing.T) {
	db, ctx := open(t)
	if err := seed.Ensure(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := migrate.Up(ctx, db, migrate.Config{Dir: migrationsDir(t)}); err != nil {
		t.Fatal(err)
	}
	people, err := db.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(people) != 3 {
		t.Fatalf("count %d", len(people))
	}
}

func TestListFiltersRole(t *testing.T) {
	db, ctx := open(t)
	if err := seed.Ensure(ctx, db); err != nil {
		t.Fatal(err)
	}
	people, err := db.List(ctx, "Keeper")
	if err != nil {
		t.Fatal(err)
	}
	if len(people) != 1 || people[0].Name != "Ben West" {
		t.Fatalf("%+v", people)
	}
}

func open(t *testing.T) (*store.DB, context.Context) {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "fort.db")
	db, err := store.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.DB().Close() })
	if err := migrate.Up(ctx, db, migrate.Config{Dir: migrationsDir(t)}); err != nil {
		t.Fatal(err)
	}
	return db, ctx
}

func migrationsDir(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, "migrations")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
