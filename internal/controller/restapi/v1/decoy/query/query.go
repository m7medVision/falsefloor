package query

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/m7medvision/falsefloor/internal/controller/restapi"
	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/apierr"
	httpapi "github.com/m7medvision/falsefloor/internal/controller/restapi/v1/decoy/api"
	decoyquery "github.com/m7medvision/falsefloor/internal/usecase/decoy/query"
)

func Mount(h *httpapi.Handler, api huma.API) {
	listUsers(h, api)
	getConfig(h, api)
	listLegacyStaff(h, api)
}

func listUsers(h *httpapi.Handler, api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "decoy-admin-users",
		Method:      http.MethodGet,
		Path:        "/admin/users",
		Tags:        []string{httpapi.Tag},
		Hidden:      true,
		Errors:      apierr.QueryErrors(),
	}, func(ctx context.Context, _ *struct{}) (*httpapi.UsersOutput, error) {
		client := restapi.ClientFrom(ctx)

		users, err := h.Queries.Users.Handle(ctx, decoyquery.ListUsers{
			ClientIP:  client.IP,
			UserAgent: client.UserAgent,
		})
		if err != nil {
			return nil, apierr.Problem(ctx, h.Log, err, "decoyListUsers")
		}

		return &httpapi.UsersOutput{Body: users}, nil
	})
}

func getConfig(h *httpapi.Handler, api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "decoy-debug-env",
		Method:      http.MethodGet,
		Path:        "/debug/env",
		Tags:        []string{httpapi.Tag},
		Hidden:      true,
		Errors:      apierr.QueryErrors(),
	}, func(ctx context.Context, _ *struct{}) (*httpapi.ConfigOutput, error) {
		client := restapi.ClientFrom(ctx)

		entries, err := h.Queries.Config.Handle(ctx, decoyquery.GetConfig{
			ClientIP:  client.IP,
			UserAgent: client.UserAgent,
		})
		if err != nil {
			return nil, apierr.Problem(ctx, h.Log, err, "decoyGetConfig")
		}

		return &httpapi.ConfigOutput{Body: entries}, nil
	})
}

func listLegacyStaff(h *httpapi.Handler, api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "decoy-legacy-staff",
		Method:      http.MethodGet,
		Path:        "/legacy/staff",
		Tags:        []string{httpapi.Tag},
		Hidden:      true,
		Errors:      apierr.QueryErrors(),
	}, func(ctx context.Context, _ *struct{}) (*httpapi.LegacyStaffOutput, error) {
		client := restapi.ClientFrom(ctx)

		people, err := h.Queries.LegacyStaff.Handle(ctx, decoyquery.ListLegacyStaff{
			ClientIP:  client.IP,
			UserAgent: client.UserAgent,
		})
		if err != nil {
			return nil, apierr.Problem(ctx, h.Log, err, "decoyListLegacyStaff")
		}

		return &httpapi.LegacyStaffOutput{Body: people}, nil
	})
}
