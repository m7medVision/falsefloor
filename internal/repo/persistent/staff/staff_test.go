package staff_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/skudra-go/ant/migrate"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	persiststaff "github.com/m7medvision/falsefloor/internal/repo/persistent/staff"
	"github.com/m7medvision/falsefloor/internal/seed"
	staffusecase "github.com/m7medvision/falsefloor/internal/usecase/staff"
	"github.com/m7medvision/falsefloor/pkg/antdb"
)

func TestCreateKeepsApostropheAndSeed(t *testing.T) {
	t.Parallel()

	_, repo := open(t)
	seedStaff(t, repo)

	person, err := staffentity.New("Ada's clerk", "Guide", "Lobby")
	if err != nil {
		t.Fatal(err)
	}

	person, err = repo.Create(t.Context(), person)
	if err != nil {
		t.Fatal(err)
	}

	got, err := repo.Get(t.Context(), person.ID)
	if err != nil {
		t.Fatal(err)
	}

	if got.Name != "Ada's clerk" {
		t.Fatalf("name %s", got.Name)
	}

	people, err := repo.List(t.Context(), "")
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
	t.Parallel()

	_, repo := open(t)
	person, err := staffentity.New("Ada North", "Clerk", "Front desk")
	if err != nil {
		t.Fatal(err)
	}

	person, err = repo.Create(t.Context(), person)
	if err != nil {
		t.Fatal(err)
	}

	loaded := person.Version
	first := person
	first.Role = "Guide"

	first, err = repo.Save(t.Context(), first, loaded)
	if err != nil {
		t.Fatal(err)
	}

	second := person
	second.Role = "Keeper"

	_, err = repo.Save(t.Context(), second, loaded)
	if !errors.Is(err, staffentity.ErrConflict) {
		t.Fatalf("got %v", err)
	}

	got, err := repo.Get(t.Context(), person.ID)
	if err != nil {
		t.Fatal(err)
	}

	if got.Role != "Guide" || got.Version != first.Version {
		t.Fatalf("%+v", got)
	}
}

func TestEnsureTwiceKeepsEdit(t *testing.T) {
	t.Parallel()

	_, repo := open(t)
	seedStaff(t, repo)

	person, err := repo.Load(t.Context(), 2)
	if err != nil {
		t.Fatal(err)
	}

	person.Role = "Changed"

	if _, err = repo.Save(t.Context(), person, person.Version); err != nil {
		t.Fatal(err)
	}

	seedStaff(t, repo)

	got, err := repo.Get(t.Context(), 2)
	if err != nil {
		t.Fatal(err)
	}

	if got.Role != "Changed" {
		t.Fatalf("role %s", got.Role)
	}

	people, err := repo.List(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}

	if len(people) != 3 {
		t.Fatalf("count %d", len(people))
	}
}

func TestUpTwiceKeepsRows(t *testing.T) {
	t.Parallel()

	db, repo := open(t)
	seedStaff(t, repo)

	if err := migrate.Up(t.Context(), db.App(), migrate.Config{Dir: migrationsDir(t)}); err != nil {
		t.Fatal(err)
	}

	people, err := repo.List(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}

	if len(people) != 3 {
		t.Fatalf("count %d", len(people))
	}
}

func TestListFiltersRole(t *testing.T) {
	t.Parallel()

	_, repo := open(t)
	seedStaff(t, repo)

	people, err := repo.List(t.Context(), "Keeper")
	if err != nil {
		t.Fatal(err)
	}

	if len(people) != 1 || people[0].Name != "Ben West" {
		t.Fatalf("%+v", people)
	}
}

func open(t *testing.T) (*antdb.DB, *persiststaff.Repo) {
	t.Helper()

	db, err := antdb.Open(t.Context(), filepath.Join(t.TempDir(), "fort.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(db.Close)

	if err = migrate.Up(t.Context(), db.App(), migrate.Config{Dir: migrationsDir(t)}); err != nil {
		t.Fatal(err)
	}

	return db, persiststaff.NewRepo(db)
}

func seedStaff(t *testing.T, repo *persiststaff.Repo) {
	t.Helper()

	uc := staffusecase.New(staffusecase.Deps{Writer: repo, Reader: repo})
	if err := seed.Run(t.Context(), seed.Env{Staff: uc}, seed.All()); err != nil {
		t.Fatal(err)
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
