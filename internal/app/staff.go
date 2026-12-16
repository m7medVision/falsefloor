package app

import (
	"github.com/danielgtaylor/huma/v2"

	reststaff "github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff"
	persiststaff "github.com/m7medvision/falsefloor/internal/repo/persistent/staff"
	staffusecase "github.com/m7medvision/falsefloor/internal/usecase/staff"
	"github.com/m7medvision/falsefloor/pkg/antdb"
)

func staffModule() module {
	return module{
		rest: func(api huma.API, d *deps) {
			reststaff.NewRoutes(api, newStaffUseCases(d.db), d.l)
		},
	}
}

func newStaffUseCases(db *antdb.DB) staffusecase.UseCases {
	repo := persiststaff.NewRepo(db)

	return staffusecase.New(staffusecase.Deps{Writer: repo, Reader: repo})
}
