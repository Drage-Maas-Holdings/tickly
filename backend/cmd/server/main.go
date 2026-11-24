// The tickly API server. This is the only file that picks a store adapter.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tickly/backend/internal/api"
	"tickly/backend/internal/store"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	listen := os.Getenv("LISTEN")
	if listen == "" {
		listen = ":8080"
	}
	// SQLite in WAL mode, on the volume the Deployment mounts at /data (AGENTS.md, "Storage").
	path := os.Getenv("DATABASE_PATH")
	if path == "" {
		return errors.New("DATABASE_PATH is not set; it names the SQLite file, such as /data/tickly.db")
	}
	requesterToken := os.Getenv("REQUESTER_TOKEN")
	if requesterToken == "" {
		return errors.New("REQUESTER_TOKEN is not set; it is the requester's secret token")
	}
	staffToken := os.Getenv("STAFF_TOKEN")
	if staffToken == "" {
		return errors.New("STAFF_TOKEN is not set; it is the staff member's secret token")
	}
	if requesterToken == staffToken {
		return errors.New("REQUESTER_TOKEN and STAFF_TOKEN must differ")
	}
	tokens := api.Tokens{
		Requesters: map[string]int64{requesterToken: 1}, // the fixed test requester
		Staff:      map[string]int64{staffToken: 1},     // the staff user the migration seeds
	}
	opening, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	s, err := store.NewSQLite(opening, path)
	if err != nil {
		return err
	}
	defer s.Close()

	server := &http.Server{
		Addr:              listen,
		Handler:           api.New(s, log, tokens),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Kubernetes sends SIGTERM and waits 30 seconds before it kills the pod.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	failed := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", listen)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			failed <- err
		}
	}()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdown, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return server.Shutdown(shutdown)
}
