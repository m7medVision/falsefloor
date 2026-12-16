package api

import (
	"log/slog"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffcommand "github.com/m7medvision/falsefloor/internal/usecase/staff/command"
	staffquery "github.com/m7medvision/falsefloor/internal/usecase/staff/query"
)

const Tag = "staff"

type Handler struct {
	Commands staffcommand.Handlers
	Queries  staffquery.Handlers
	Log      *slog.Logger
}

type CreateStaff struct {
	_ struct{} `additionalProperties:"true"`

	Name string `json:"name" minLength:"1" maxLength:"80" example:"Ada North"`
	Role string `json:"role" minLength:"1" maxLength:"80" example:"Clerk"`
	Note string `json:"note" maxLength:"500" example:"Front desk"`
}

type EditStaff struct {
	_ struct{} `additionalProperties:"true"`

	Role    string `json:"role" minLength:"1" maxLength:"80" example:"Guide"`
	Note    string `json:"note" maxLength:"500" example:"Lobby"`
	Version int64  `json:"version" example:"1"`
}

type Version struct {
	Version int64 `json:"version" example:"1"`
}

type ListStaffInput struct {
	Q string `query:"q" required:"false"`
}

type StaffPathInput struct {
	ID int64 `path:"id" example:"1"`
}

type CreateStaffInput struct {
	Body CreateStaff
}

type EditStaffInput struct {
	ID   int64 `path:"id" example:"1"`
	Body EditStaff
}

type ConfirmStaffInput struct {
	ID   int64 `path:"id" example:"1"`
	Body Version
}

type LeaveStaffInput struct {
	ID   int64 `path:"id" example:"1"`
	Body Version
}

type StaffOutput struct {
	Body staffentity.Staff
}

type ListStaffOutput struct {
	Body []staffentity.Staff
}
