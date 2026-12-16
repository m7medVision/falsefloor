package command

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/apierr"
	httpapi "github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff/api"
	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffcommand "github.com/m7medvision/falsefloor/internal/usecase/staff/command"
)

func Mount(h *httpapi.Handler, api huma.API) {
	createStaff(h, api)
	editStaff(h, api)
	confirmStaff(h, api)
	leaveStaff(h, api)
}

func createStaff(h *httpapi.Handler, api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID:   "create-staff",
		Method:        http.MethodPost,
		Path:          "/staff",
		Tags:          []string{httpapi.Tag},
		DefaultStatus: http.StatusCreated,
		Errors:        apierr.CommandErrors(http.StatusUnprocessableEntity),
	}, func(ctx context.Context, input *httpapi.CreateStaffInput) (*httpapi.StaffOutput, error) {
		person, err := h.Commands.Create.Handle(ctx, staffcommand.CreateStaff{
			Name: input.Body.Name,
			Role: input.Body.Role,
			Note: input.Body.Note,
		})
		if err != nil {
			return nil, apierr.Problem(ctx, h.Log, err, "createStaff")
		}

		return &httpapi.StaffOutput{Body: person}, nil
	})
}

func editStaff(h *httpapi.Handler, api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "edit-staff",
		Method:      http.MethodPatch,
		Path:        "/staff/{id}",
		Tags:        []string{httpapi.Tag},
		Errors:      apierr.CommandErrors(http.StatusNotFound, http.StatusUnprocessableEntity),
	}, func(ctx context.Context, input *httpapi.EditStaffInput) (*httpapi.StaffOutput, error) {
		person, err := h.Commands.Edit.Handle(ctx, staffcommand.EditStaff{
			ID:      staffentity.ID(input.ID),
			Role:    input.Body.Role,
			Note:    input.Body.Note,
			Version: input.Body.Version,
		})
		if err != nil {
			return nil, apierr.Problem(ctx, h.Log, err, "editStaff")
		}

		return &httpapi.StaffOutput{Body: person}, nil
	})
}

func confirmStaff(h *httpapi.Handler, api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "confirm-staff",
		Method:      http.MethodPost,
		Path:        "/staff/{id}/confirm",
		Tags:        []string{httpapi.Tag},
		Errors:      apierr.CommandErrors(http.StatusNotFound, http.StatusUnprocessableEntity),
	}, func(ctx context.Context, input *httpapi.ConfirmStaffInput) (*httpapi.StaffOutput, error) {
		person, err := h.Commands.Confirm.Handle(ctx, staffcommand.ConfirmStaff{
			ID:      staffentity.ID(input.ID),
			Version: input.Body.Version,
		})
		if err != nil {
			return nil, apierr.Problem(ctx, h.Log, err, "confirmStaff")
		}

		return &httpapi.StaffOutput{Body: person}, nil
	})
}

func leaveStaff(h *httpapi.Handler, api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "leave-staff",
		Method:      http.MethodPost,
		Path:        "/staff/{id}/leave",
		Tags:        []string{httpapi.Tag},
		Errors:      apierr.CommandErrors(http.StatusNotFound, http.StatusUnprocessableEntity),
	}, func(ctx context.Context, input *httpapi.LeaveStaffInput) (*httpapi.StaffOutput, error) {
		person, err := h.Commands.Leave.Handle(ctx, staffcommand.LeaveStaff{
			ID:      staffentity.ID(input.ID),
			Version: input.Body.Version,
		})
		if err != nil {
			return nil, apierr.Problem(ctx, h.Log, err, "leaveStaff")
		}

		return &httpapi.StaffOutput{Body: person}, nil
	})
}
