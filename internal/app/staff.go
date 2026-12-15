package app

import (
	"net/http"

	"honeypot_golang/internal/controller/restapi/v1/staff"
	staffcommand "honeypot_golang/internal/usecase/staff/command"
	staffquery "honeypot_golang/internal/usecase/staff/query"
)

func mount(mux *http.ServeMux, commands staffcommand.Commands, queries staffquery.Queries) {
	staff.Mount(mux, commands, queries)
}
