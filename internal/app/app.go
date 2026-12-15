package app

import (
	"context"
	"net/http"
	"os"

	"honeypot_golang/internal/repo/staff/store"
	seed "honeypot_golang/internal/seed/staff"
	staffcommand "honeypot_golang/internal/usecase/staff/command"
	staffquery "honeypot_golang/internal/usecase/staff/query"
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
	mux := http.NewServeMux()
	mount(mux, staffcommand.Commands{Repo: db}, staffquery.Queries{Repo: db})
	server := &http.Server{Addr: addr, Handler: mux}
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
