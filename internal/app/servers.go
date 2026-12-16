package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

const (
	_readTimeout     = 5 * time.Second
	_writeTimeout    = 15 * time.Second
	_shutdownTimeout = 3 * time.Second
)

func newHTTPServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:         addr,
		Handler:      h,
		ReadTimeout:  _readTimeout,
		WriteTimeout: _writeTimeout,
	}
}

func serveHTTP(ctx context.Context, srv *http.Server, drain time.Duration, l *slog.Logger) error {
	var lc net.ListenConfig

	ln, err := lc.Listen(context.WithoutCancel(ctx), "tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("http server - listen: %w", err)
	}

	l.Info("server started", "server", "http", "address", ln.Addr().String())

	served := make(chan error, 1)

	go func() { served <- srv.Serve(ln) }()

	select {
	case err = <-served:
		return fmt.Errorf("http server - serve: %w", err)
	case <-ctx.Done():
	}

	if err = stopHTTP(context.WithoutCancel(ctx), srv, drain, l); err != nil {
		return fmt.Errorf("http server - stop: %w", err)
	}

	if err = <-served; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server - serve: %w", err)
	}

	l.Info("server stopped", "server", "http")

	return nil
}

func stopHTTP(ctx context.Context, srv *http.Server, drain time.Duration, l *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, drain)
	defer cancel()

	err := srv.Shutdown(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	l.Warn("server dropped the work still in flight after the drain", "server", "http", "drain", drain.String())

	return srv.Close()
}
