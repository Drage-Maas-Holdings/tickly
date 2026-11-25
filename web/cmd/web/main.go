// The tickly staff web screen. It renders HTML and calls the API's staff routes with
// STAFF_TOKEN, so the browser never sees the token.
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

	"tickly/web/internal/apiclient"
	"tickly/web/internal/screen"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log, os.Getenv); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

// config is what the server needs from the environment.
type config struct {
	listen     string
	apiURL     string
	staffToken string
	staffName  string
	staffRole  string
}

// loadConfig reads the environment. It refuses an empty API_URL or STAFF_TOKEN, because the
// screen can neither reach the API nor act as staff without them.
func loadConfig(getenv func(string) string) (config, error) {
	listen := getenv("LISTEN")
	if listen == "" {
		listen = ":8080"
	}
	apiURL := getenv("API_URL")
	if apiURL == "" {
		return config{}, errors.New("API_URL is not set; it is the API's address, such as http://api")
	}
	staffToken := getenv("STAFF_TOKEN")
	if staffToken == "" {
		return config{}, errors.New("STAFF_TOKEN is not set; it is the staff member's secret token")
	}
	// The navbar names the staff member the token belongs to. There is no sign-in yet, so
	// the name and role are config, with the demo user's as defaults.
	staffName := getenv("STAFF_NAME")
	if staffName == "" {
		staffName = "Demo staff"
	}
	staffRole := getenv("STAFF_ROLE")
	if staffRole == "" {
		staffRole = "Administrator"
	}
	return config{listen: listen, apiURL: apiURL, staffToken: staffToken, staffName: staffName, staffRole: staffRole}, nil
}

func run(log *slog.Logger, getenv func(string) string) error {
	cfg, err := loadConfig(getenv)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              cfg.listen,
		Handler:           screen.New(apiclient.New(cfg.apiURL, cfg.staffToken), log, time.Now, screen.User{Name: cfg.staffName, Role: cfg.staffRole}),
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
		log.Info("listening", "addr", cfg.listen)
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
