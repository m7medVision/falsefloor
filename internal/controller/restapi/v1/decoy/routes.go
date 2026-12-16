package decoy

import (
	"log/slog"

	"github.com/danielgtaylor/huma/v2"

	httpapi "github.com/m7medvision/falsefloor/internal/controller/restapi/v1/decoy/api"
	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/decoy/command"
	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/decoy/query"
	decoyusecase "github.com/m7medvision/falsefloor/internal/usecase/decoy"
)

func NewRoutes(api huma.API, uc decoyusecase.UseCases, l *slog.Logger) {
	h := &httpapi.Handler{Commands: uc.Commands, Queries: uc.Queries, Log: l}

	command.Mount(h, api)
	query.Mount(h, api)
}
