package staff_test

import (
	"context"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/m7medvision/falsefloor/internal/controller/restapi/resttest"
	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff"
	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffusecase "github.com/m7medvision/falsefloor/internal/usecase/staff"
)

type fakeStaff struct {
	people   map[staffentity.ID]staffentity.Staff
	created  int
	saved    int
	gotQuery string
	err      error
}

func newFakeStaff(t *testing.T) *fakeStaff {
	t.Helper()

	f := &fakeStaff{people: map[staffentity.ID]staffentity.Staff{}}
	seedPerson(t, f, 1, "Ada North", "Clerk", "Front desk", staffentity.Probation)
	seedPerson(t, f, 2, "Ben West", "Keeper", "Store room", staffentity.Active)
	seedPerson(t, f, 3, "Cy East", "Auditor", "Year end", staffentity.Left)

	return f
}

func seedPerson(t *testing.T, f *fakeStaff, id staffentity.ID, name, role, note string, status staffentity.Status) {
	t.Helper()

	person, err := staffentity.New(name, role, note)
	if err != nil {
		t.Fatal(err)
	}

	person.ID = id
	person.Status = status
	person.Version = 1
	f.people[id] = person
}

func (f *fakeStaff) Create(_ context.Context, person staffentity.Staff) (staffentity.Staff, error) {
	f.created++

	var next staffentity.ID = 1
	for id := range f.people {
		if id >= next {
			next = id + 1
		}
	}

	person.ID = next
	person.Version = 1
	f.people[person.ID] = person

	return person, nil
}

func (f *fakeStaff) Save(_ context.Context, person staffentity.Staff, loadedVersion int64) (staffentity.Staff, error) {
	f.saved++
	person.Version = loadedVersion + 1
	f.people[person.ID] = person

	return person, nil
}

func (f *fakeStaff) Load(_ context.Context, id staffentity.ID) (staffentity.Staff, error) {
	if f.err != nil {
		return staffentity.Staff{}, f.err
	}

	person, ok := f.people[id]
	if !ok {
		return staffentity.Staff{}, staffentity.ErrNotFound
	}

	return person, nil
}

func (f *fakeStaff) Get(ctx context.Context, id staffentity.ID) (staffentity.Staff, error) {
	return f.Load(ctx, id)
}

func (f *fakeStaff) List(_ context.Context, text string) ([]staffentity.Staff, error) {
	f.gotQuery = text

	if f.err != nil {
		return nil, f.err
	}

	people := make([]staffentity.Staff, 0, len(f.people))

	for _, person := range f.people {
		if text == "" || strings.Contains(person.Name, text) || strings.Contains(person.Role, text) {
			people = append(people, person)
		}
	}

	sort.Slice(people, func(i, j int) bool { return people[i].ID < people[j].ID })

	return people, nil
}

func newRouter(f *fakeStaff) http.Handler {
	return resttest.NewRouter(func(api huma.API, l *slog.Logger) {
		uc := staffusecase.New(staffusecase.Deps{Writer: f, Reader: f})
		staff.NewRoutes(api, uc, l)
	})
}
