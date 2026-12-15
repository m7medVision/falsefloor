package staff

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"honeypot_golang/internal/controller/restapi/v1/login"
	"honeypot_golang/internal/controller/restapi/v1/staff/command"
	"honeypot_golang/internal/controller/restapi/v1/staff/query"
	staffcommand "honeypot_golang/internal/usecase/staff/command"
	staffquery "honeypot_golang/internal/usecase/staff/query"
)

type Operation struct {
	Method string
	Path   string
}

func Operations() []Operation {
	return []Operation{
		{Method: http.MethodPost, Path: "/login"},
		{Method: http.MethodGet, Path: "/staff"},
		{Method: http.MethodPost, Path: "/staff"},
		{Method: http.MethodGet, Path: "/staff/{id}"},
		{Method: http.MethodPatch, Path: "/staff/{id}"},
		{Method: http.MethodPost, Path: "/staff/{id}/confirm"},
		{Method: http.MethodPost, Path: "/staff/{id}/leave"},
	}
}

func Register(api huma.API, commands staffcommand.Commands, queries staffquery.Queries) {
	login.Register(api)
	command.Register(api, commands)
	query.Register(api, queries)
}

func Mount(mux *http.ServeMux, commands staffcommand.Commands, queries staffquery.Queries) {
	Register(humago.New(mux, huma.DefaultConfig("Staff board", "1.0.0")), commands, queries)
}
