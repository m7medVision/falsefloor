package api

import (
	"log/slog"

	decoyentity "github.com/m7medvision/falsefloor/internal/entity/decoy"
	decoycommand "github.com/m7medvision/falsefloor/internal/usecase/decoy/command"
	decoyquery "github.com/m7medvision/falsefloor/internal/usecase/decoy/query"
)

const Tag = "decoy"

type Handler struct {
	Commands decoycommand.Handlers
	Queries  decoyquery.Handlers
	Log      *slog.Logger
}

type Login struct {
	_ struct{} `additionalProperties:"true"`

	Username string `json:"username" required:"false" example:"admin"`
	Password string `json:"password" required:"false" example:"secret"`
}

type AdminQuery struct {
	_ struct{} `additionalProperties:"true"`

	Query string `json:"query" required:"false" example:"SELECT * FROM users"`
}

type LoginInput struct {
	Body Login
}

type AdminQueryInput struct {
	Body AdminQuery
}

type SessionOutput struct {
	Body decoyentity.Session
}

type UsersOutput struct {
	Body []decoyentity.User
}

type ConfigOutput struct {
	Body []decoyentity.ConfigEntry
}

type LegacyStaffOutput struct {
	Body []decoyentity.LegacyStaff
}

type QueryResultOutput struct {
	Body decoyentity.QueryResult
}
