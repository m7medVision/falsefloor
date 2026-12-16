package decoy

import (
	decoyrepo "github.com/m7medvision/falsefloor/internal/repo/decoy"
	"github.com/m7medvision/falsefloor/internal/usecase/decoy/command"
	"github.com/m7medvision/falsefloor/internal/usecase/decoy/query"
)

type Deps struct {
	Reader decoyrepo.Reader
	Writer decoyrepo.Writer
}

type UseCases struct {
	Commands command.Handlers
	Queries  query.Handlers
}

func New(d Deps) UseCases {
	return UseCases{
		Commands: command.Handlers{
			Login:      command.LoginHandler{Hits: d.Writer},
			AdminQuery: command.AdminQueryHandler{Hits: d.Writer},
			Seed:       command.SeedCatalogHandler{Reader: d.Reader, Writer: d.Writer},
		},
		Queries: query.Handlers{
			Users:       query.ListUsersHandler{Reader: d.Reader, Hits: d.Writer},
			Config:      query.GetConfigHandler{Reader: d.Reader, Hits: d.Writer},
			LegacyStaff: query.ListLegacyStaffHandler{Reader: d.Reader, Hits: d.Writer},
		},
	}
}
