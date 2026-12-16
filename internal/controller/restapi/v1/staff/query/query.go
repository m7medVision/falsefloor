package query

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	staffapi "github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff/api"
	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffquery "github.com/m7medvision/falsefloor/internal/usecase/staff/query"
)

type listInput struct {
	Q string `query:"q"`
}

type listOutput struct {
	Body []staffapi.Person
}

type getInput struct {
	ID int64 `path:"id"`
}

type getOutput struct {
	Body staffapi.Person
}

func Register(api huma.API, queries staffquery.Queries) {
	huma.Register(api, huma.Operation{
		OperationID: "list-staff",
		Method:      http.MethodGet,
		Path:        "/staff",
	}, func(ctx context.Context, input *listInput) (*listOutput, error) {
		people, err := queries.List(ctx, input.Q)
		if err != nil {
			return nil, staffapi.Error(err)
		}
		body := make([]staffapi.Person, 0, len(people))
		for _, person := range people {
			body = append(body, staffapi.From(person))
		}
		return &listOutput{Body: body}, nil
	})
	huma.Register(api, huma.Operation{
		OperationID: "get-staff",
		Method:      http.MethodGet,
		Path:        "/staff/{id}",
	}, func(ctx context.Context, input *getInput) (*getOutput, error) {
		person, err := queries.Get(ctx, entity.ID(input.ID))
		if err != nil {
			return nil, staffapi.Error(err)
		}
		return &getOutput{Body: staffapi.From(person)}, nil
	})
}
