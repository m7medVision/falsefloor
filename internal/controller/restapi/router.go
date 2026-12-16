package restapi

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

const _apiTitle = "Staff board"

func NewHandler(version string, docs bool, register func(api huma.API)) http.Handler {
	mux := http.NewServeMux()

	apiConfig := huma.DefaultConfig(_apiTitle, version)
	apiConfig.CreateHooks = nil
	apiConfig.Transformers = append(apiConfig.Transformers, hideErrorValues)

	if !docs {
		apiConfig.DocsPath = ""
		apiConfig.OpenAPIPath = ""
		apiConfig.SchemasPath = ""
	}

	api := humago.New(mux, apiConfig)
	api.UseMiddleware(clientMiddleware)
	register(api)

	return mux
}

func hideErrorValues(_ huma.Context, _ string, v any) (any, error) {
	if model, ok := v.(*huma.ErrorModel); ok {
		for _, detail := range model.Errors {
			if detail != nil {
				detail.Value = nil
			}
		}
	}

	return v, nil
}
