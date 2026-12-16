package staff

import (
	"log/slog"

	"github.com/danielgtaylor/huma/v2"

	httpapi "github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff/api"
	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff/command"
	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff/query"
	staffusecase "github.com/m7medvision/falsefloor/internal/usecase/staff"
)

func NewRoutes(api huma.API, uc staffusecase.UseCases, l *slog.Logger) {
	h := &httpapi.Handler{Commands: uc.Commands, Queries: uc.Queries, Log: l}

	command.Mount(h, api)
	query.Mount(h, api)
}
