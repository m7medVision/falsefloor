package decoy_test

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/m7medvision/falsefloor/internal/controller/restapi/resttest"
	restdecoy "github.com/m7medvision/falsefloor/internal/controller/restapi/v1/decoy"
	decoyentity "github.com/m7medvision/falsefloor/internal/entity/decoy"
	decoyusecase "github.com/m7medvision/falsefloor/internal/usecase/decoy"
)

type fakeRepo struct {
	users       []decoyentity.User
	config      []decoyentity.ConfigEntry
	legacyStaff []decoyentity.LegacyStaff
	hits        []decoyentity.Hit
	err         error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		users: []decoyentity.User{
			{Username: "admin", Role: "admin", Email: "admin@falsefloor.local"},
		},
		config: []decoyentity.ConfigEntry{
			{Key: "DB_HOST", Value: "db.internal.local"},
		},
		legacyStaff: []decoyentity.LegacyStaff{
			{ID: 1, Name: "Ada Bait", Role: "Clerk", Note: "Front desk", Status: "probation"},
		},
	}
}

func (f *fakeRepo) Users(context.Context) ([]decoyentity.User, error) {
	return f.users, f.err
}

func (f *fakeRepo) Config(context.Context) ([]decoyentity.ConfigEntry, error) {
	return f.config, f.err
}

func (f *fakeRepo) LegacyStaff(context.Context) ([]decoyentity.LegacyStaff, error) {
	return f.legacyStaff, f.err
}

func (f *fakeRepo) RecordHit(_ context.Context, hit decoyentity.Hit) error {
	f.hits = append(f.hits, hit)

	return f.err
}

func (f *fakeRepo) AddUsers(_ context.Context, users []decoyentity.User) error {
	f.users = append(f.users, users...)

	return f.err
}

func (f *fakeRepo) AddConfig(_ context.Context, entries []decoyentity.ConfigEntry) error {
	f.config = append(f.config, entries...)

	return f.err
}

func (f *fakeRepo) AddLegacyStaff(_ context.Context, people []decoyentity.LegacyStaff) error {
	f.legacyStaff = append(f.legacyStaff, people...)

	return f.err
}

func newRouter(f *fakeRepo) http.Handler {
	return resttest.NewRouter(func(api huma.API, l *slog.Logger) {
		uc := decoyusecase.New(decoyusecase.Deps{Reader: f, Writer: f})
		restdecoy.NewRoutes(api, uc, l)
	})
}
