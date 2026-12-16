package command

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/m7medvision/falsefloor/internal/controller/restapi"
	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/apierr"
	httpapi "github.com/m7medvision/falsefloor/internal/controller/restapi/v1/decoy/api"
	decoycommand "github.com/m7medvision/falsefloor/internal/usecase/decoy/command"
)

func Mount(h *httpapi.Handler, api huma.API) {
	login(h, api)
	adminQuery(h, api)
}

func login(h *httpapi.Handler, api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "decoy-login",
		Method:      http.MethodPost,
		Path:        "/login",
		Tags:        []string{httpapi.Tag},
		Hidden:      true,
		Errors:      apierr.CommandErrors(),
	}, func(ctx context.Context, input *httpapi.LoginInput) (*httpapi.SessionOutput, error) {
		client := restapi.ClientFrom(ctx)

		session, err := h.Commands.Login.Handle(ctx, decoycommand.Login{
			Username:  input.Body.Username,
			ClientIP:  client.IP,
			UserAgent: client.UserAgent,
		})
		if err != nil {
			return nil, apierr.Problem(ctx, h.Log, err, "decoyLogin")
		}

		return &httpapi.SessionOutput{Body: session}, nil
	})
}

func adminQuery(h *httpapi.Handler, api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "decoy-admin-query",
		Method:      http.MethodPost,
		Path:        "/admin/query",
		Tags:        []string{httpapi.Tag},
		Hidden:      true,
		Errors:      apierr.CommandErrors(),
	}, func(ctx context.Context, _ *httpapi.AdminQueryInput) (*httpapi.QueryResultOutput, error) {
		client := restapi.ClientFrom(ctx)

		result, err := h.Commands.AdminQuery.Handle(ctx, decoycommand.AdminQuery{
			ClientIP:  client.IP,
			UserAgent: client.UserAgent,
		})
		if err != nil {
			return nil, apierr.Problem(ctx, h.Log, err, "decoyAdminQuery")
		}

		return &httpapi.QueryResultOutput{Body: result}, nil
	})
}
