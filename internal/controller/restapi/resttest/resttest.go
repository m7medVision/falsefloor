package resttest

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/m7medvision/falsefloor/internal/controller/restapi"
)

const _version = "1.0.0"

type Routes func(api huma.API, l *slog.Logger)

func NewRouter(routes ...Routes) http.Handler {
	l := slog.New(slog.DiscardHandler)

	return restapi.NewHandler(_version, true, func(api huma.API) {
		for _, register := range routes {
			register(api, l)
		}
	})
}

func Do(ctx context.Context, handler http.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(ctx, method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}
