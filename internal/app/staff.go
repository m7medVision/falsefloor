package app

import (
	"net/http"

	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff"
	staffcommand "github.com/m7medvision/falsefloor/internal/usecase/staff/command"
	staffquery "github.com/m7medvision/falsefloor/internal/usecase/staff/query"
)

func mount(mux *http.ServeMux, commands staffcommand.Commands, queries staffquery.Queries) {
	staff.Mount(mux, commands, queries)
}
