package app

import (
	"net/http"

	"github.com/m7medvision/falsefloor/config"
	"github.com/m7medvision/falsefloor/internal/controller/restapi"
)

const _healthzPath = "/healthz"

func newHTTPHandler(cfg *config.Config, d *deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(_healthzPath, healthz)
	mux.Handle("/", restapi.NewHandler(cfg.App.Version, cfg.Docs.Enabled, registerREST(d)))

	return mux
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
