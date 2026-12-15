package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	gate "github.com/m7medvision/falsefloor/internal/controller/restapi/honeypot"
	"github.com/m7medvision/falsefloor/internal/repo/sighting"
	"github.com/m7medvision/falsefloor/internal/repo/staff/store"
	seed "github.com/m7medvision/falsefloor/internal/seed/staff"
	record "github.com/m7medvision/falsefloor/internal/usecase/sighting/command"
	staffcommand "github.com/m7medvision/falsefloor/internal/usecase/staff/command"
	staffquery "github.com/m7medvision/falsefloor/internal/usecase/staff/query"
)

func Run(ctx context.Context) error {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	db, err := store.Open(ctx, os.Getenv("SQLITE_PATH"))
	if err != nil {
		return err
	}
	defer db.DB().Close()
	if err := seed.Ensure(ctx, db); err != nil {
		return err
	}
	config := os.Getenv("CORAZA_CONF")
	if config == "" {
		config = filepath.Join("config", "coraza.conf")
	}
	waf, err := gate.Load(config)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "%s\n", gate.Version())
	mux := http.NewServeMux()
	mount(mux, staffcommand.Commands{Repo: db}, staffquery.Queries{Repo: db})
	handler := &gate.Gate{
		Next: mux,
		WAF:  waf,
		Log:  record.Command{Log: sighting.NewLog(os.Stderr)},
	}
	server := &http.Server{Addr: addr, Handler: handler}
	go func() {
		<-ctx.Done()
		_ = server.Close()
	}()
	err = server.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}
