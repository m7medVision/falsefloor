package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"honeypot_golang/internal/repo/honeypot/decoy"
	"honeypot_golang/internal/repo/honeypot/detector"
	"honeypot_golang/internal/repo/sighting"
	"honeypot_golang/internal/repo/staff/store"
	seed "honeypot_golang/internal/seed/staff"
	honeypotusecase "honeypot_golang/internal/usecase/honeypot"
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
	honeypotPath := os.Getenv("HONEYPOT_SQLITE_PATH")
	if honeypotPath == "" {
		honeypotPath = filepath.Join("data", "honeypot.db")
	}
	bait, err := store.Open(ctx, honeypotPath)
	if err != nil {
		return err
	}
	if err := seed.EnsureHoneypot(ctx, bait); err != nil {
		_ = bait.DB().Close()
		return err
	}
	_ = bait.DB().Close()
	decoyDB, err := decoy.Open(ctx, honeypotPath)
	if err != nil {
		return err
	}
	defer decoyDB.Close()
	config := os.Getenv("CORAZA_CONF")
	if config == "" {
		config = filepath.Join("config", "coraza.conf")
	}
	detect, err := detector.Load(config)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "%s\n", detector.Version())
	guard := honeypotusecase.Guard{
		Detector:  detect,
		Decoy:     decoyDB,
		Sightings: record.Command{Log: sighting.NewLog(os.Stderr)},
	}
	lookup := lookupQueries{real: db, guard: guard}
	mux := http.NewServeMux()
	mount(mux, staffcommand.Commands{Repo: db}, staffquery.Queries{Repo: lookup})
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
