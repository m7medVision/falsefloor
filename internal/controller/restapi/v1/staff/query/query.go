package query

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/apierr"
	httpapi "github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff/api"
	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffquery "github.com/m7medvision/falsefloor/internal/usecase/staff/query"
)

func Mount(h *httpapi.Handler, api huma.API) {
	listStaff(h, api)
	getStaff(h, api)
}

func listStaff(h *httpapi.Handler, api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-staff",
		Method:      http.MethodGet,
		Path:        "/staff",
		Tags:        []string{httpapi.Tag},
		Errors:      apierr.QueryErrors(),
	}, func(ctx context.Context, input *httpapi.ListStaffInput) (*httpapi.ListStaffOutput, error) {
		people, err := h.Queries.List.Handle(ctx, staffquery.ListStaff{Text: input.Q})
		if err != nil {
			return nil, apierr.Problem(ctx, h.Log, err, "listStaff")
		}

		return &httpapi.ListStaffOutput{Body: people}, nil
	})
}

func getStaff(h *httpapi.Handler, api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-staff",
		Method:      http.MethodGet,
		Path:        "/staff/{id}",
		Tags:        []string{httpapi.Tag},
		Errors:      apierr.QueryErrors(http.StatusNotFound),
	}, func(ctx context.Context, input *httpapi.StaffPathInput) (*httpapi.StaffOutput, error) {
		person, err := h.Queries.Get.Handle(ctx, staffquery.GetStaff{ID: staffentity.ID(input.ID)})
		if err != nil {
			return nil, apierr.Problem(ctx, h.Log, err, "getStaff")
		}

		return &httpapi.StaffOutput{Body: person}, nil
	})
}
