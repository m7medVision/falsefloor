package login

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type input struct {
	Body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
}

type output struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
	Body      struct {
		Session string `json:"session"`
	}
}

func Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "login",
		Method:      http.MethodPost,
		Path:        "/login",
	}, func(context.Context, *input) (*output, error) {
		return &output{
			SetCookie: http.Cookie{Name: "session", Value: "decoy"},
			Body: struct {
				Session string `json:"session"`
			}{Session: "decoy"},
		}, nil
	})
}
