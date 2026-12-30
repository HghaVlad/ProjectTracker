package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	_ "github.com/lib/pq"

	"github.com/HghaVlad/ProjectTracker/backend/configs"
)

func Run(ctx context.Context, cfg configs.Config) error {
	db, err := sql.Open("postgres", cfg.Database.URL)
	if err != nil {
		return errors.New("invalid database configuration")
	}
	defer db.Close()

	server := &http.Server{
		Handler:           routes(db),
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}
	listener, err := net.Listen("tcp", cfg.HTTP.Addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	slog.Info("api listening", "addr", listener.Addr())
	return serve(ctx, server, listener, cfg.HTTP.ShutdownTimeout)
}

func serve(ctx context.Context, server *http.Server, listener net.Listener, timeout time.Duration) error {
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		slog.Info("shutting down api", "timeout", timeout)
	}

	// The signal context is already cancelled. Active requests get their own grace period.
	shutdown, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil {
		_ = server.Close()
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
