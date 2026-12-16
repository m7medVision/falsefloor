package app

import (
	"github.com/danielgtaylor/huma/v2"

	restdecoy "github.com/m7medvision/falsefloor/internal/controller/restapi/v1/decoy"
	persistdecoy "github.com/m7medvision/falsefloor/internal/repo/persistent/decoy"
	decoyusecase "github.com/m7medvision/falsefloor/internal/usecase/decoy"
	"github.com/m7medvision/falsefloor/pkg/antdb"
)

func decoyModule() module {
	return module{
		rest: func(api huma.API, d *deps) {
			restdecoy.NewRoutes(api, newDecoyUseCases(d.db), d.l)
		},
	}
}

func newDecoyUseCases(db *antdb.DB) decoyusecase.UseCases {
	repo := persistdecoy.NewRepo(db)

	return decoyusecase.New(decoyusecase.Deps{Reader: repo, Writer: repo})
}
