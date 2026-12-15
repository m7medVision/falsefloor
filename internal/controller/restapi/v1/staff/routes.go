package staff

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff/command"
	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff/query"
	staffcommand "github.com/m7medvision/falsefloor/internal/usecase/staff/command"
	staffquery "github.com/m7medvision/falsefloor/internal/usecase/staff/query"
)

func Register(api huma.API, commands staffcommand.Commands, queries staffquery.Queries) {
	command.Register(api, commands)
	query.Register(api, queries)
}

func Mount(mux *http.ServeMux, commands staffcommand.Commands, queries staffquery.Queries) {
	Register(humago.New(mux, huma.DefaultConfig("Staff board", "1.0.0")), commands, queries)
}
