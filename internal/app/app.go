package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	gate "honeypot_golang/internal/controller/restapi/honeypot"
	"honeypot_golang/internal/honeypot/bait"
	"honeypot_golang/internal/repo/sighting"
	"honeypot_golang/internal/repo/staff/store"
	seed "honeypot_golang/internal/seed/staff"
	usecase "honeypot_golang/internal/usecase/honeypot"
	record "honeypot_golang/internal/usecase/sighting/command"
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
	baitDB, err := bait.Open(ctx, os.Getenv("BAIT_PATH"))
	if err != nil {
		return err
	}
	defer baitDB.DB().Close()
	if err := bait.Ensure(ctx, baitDB); err != nil {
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
		Next:   mux,
		WAF:    waf,
		Answer: usecase.Answer{People: baitDB},
		Routes: Routes(baitDB),
		Log:    record.Command{Log: sighting.NewLog(os.Stderr)},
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
