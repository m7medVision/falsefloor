package command

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	staffapi "github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff/api"
	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffcommand "github.com/m7medvision/falsefloor/internal/usecase/staff/command"
)

type createInput struct {
	Body struct {
		Name string `json:"name" minLength:"1" maxLength:"80"`
		Role string `json:"role" minLength:"1" maxLength:"80"`
		Note string `json:"note" maxLength:"500"`
	}
}

type personOutput struct {
	Body staffapi.Person
}

type editInput struct {
	ID   int64 `path:"id"`
	Body struct {
		Role    string `json:"role" minLength:"1" maxLength:"80"`
		Note    string `json:"note" maxLength:"500"`
		Version int64  `json:"version"`
	}
}

type stepInput struct {
	ID   int64 `path:"id"`
	Body struct {
		Version int64 `json:"version"`
	}
}

func Register(api huma.API, commands staffcommand.Commands) {
	huma.Register(api, huma.Operation{
		OperationID:   "create-staff",
		Method:        http.MethodPost,
		Path:          "/staff",
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, input *createInput) (*personOutput, error) {
		person, err := commands.Create(ctx, input.Body.Name, input.Body.Role, input.Body.Note)
		if err != nil {
			return nil, staffapi.Error(err)
		}
		return &personOutput{Body: staffapi.FromCommand(person)}, nil
	})
	huma.Register(api, huma.Operation{
		OperationID: "edit-staff",
		Method:      http.MethodPatch,
		Path:        "/staff/{id}",
	}, func(ctx context.Context, input *editInput) (*personOutput, error) {
		person, err := commands.Edit(ctx, entity.ID(input.ID), input.Body.Role, input.Body.Note, input.Body.Version)
		if err != nil {
			return nil, staffapi.Error(err)
		}
		return &personOutput{Body: staffapi.FromCommand(person)}, nil
	})
	huma.Register(api, huma.Operation{
		OperationID: "confirm-staff",
		Method:      http.MethodPost,
		Path:        "/staff/{id}/confirm",
	}, func(ctx context.Context, input *stepInput) (*personOutput, error) {
		person, err := commands.Confirm(ctx, entity.ID(input.ID), input.Body.Version)
		if err != nil {
			return nil, staffapi.Error(err)
		}
		return &personOutput{Body: staffapi.FromCommand(person)}, nil
	})
	huma.Register(api, huma.Operation{
		OperationID: "leave-staff",
		Method:      http.MethodPost,
		Path:        "/staff/{id}/leave",
	}, func(ctx context.Context, input *stepInput) (*personOutput, error) {
		person, err := commands.Leave(ctx, entity.ID(input.ID), input.Body.Version)
		if err != nil {
			return nil, staffapi.Error(err)
		}
		return &personOutput{Body: staffapi.FromCommand(person)}, nil
	})
}
