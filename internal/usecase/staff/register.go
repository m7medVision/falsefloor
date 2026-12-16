package staff

import (
	staffrepo "github.com/m7medvision/falsefloor/internal/repo/staff"
	"github.com/m7medvision/falsefloor/internal/usecase/staff/command"
	"github.com/m7medvision/falsefloor/internal/usecase/staff/query"
)

type Deps struct {
	Writer staffrepo.Writer
	Reader staffrepo.Reader
}

type UseCases struct {
	Commands command.Handlers
	Queries  query.Handlers
}

func New(d Deps) UseCases {
	return UseCases{
		Commands: command.Handlers{
			Create:  command.CreateStaffHandler{Staff: d.Writer},
			Edit:    command.EditStaffHandler{Staff: d.Writer},
			Confirm: command.ConfirmStaffHandler{Staff: d.Writer},
			Leave:   command.LeaveStaffHandler{Staff: d.Writer},
		},
		Queries: query.Handlers{
			Get:  query.GetStaffHandler{Staff: d.Reader},
			List: query.ListStaffHandler{Staff: d.Reader},
		},
	}
}
