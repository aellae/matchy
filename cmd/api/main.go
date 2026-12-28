// Command api is the Matchy server.
//
//	serve        run the web server (default)
//	migrate      apply missing database migrations, then exit
//	healthcheck  ask the local server if it is well; for Docker, whose image has
//	             no shell or curl
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // The container has no list of time zones.

	"matchy/internal/adapter/postgres"
	"matchy/internal/platform/config"
	"matchy/internal/platform/placedata"
	"matchy/migrations"
)

func main() {
	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, command); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		stop()
		os.Exit(1)
	}
}

func run(ctx context.Context, command string) error {
	commands := map[string]func(context.Context, config.Config, *slog.Logger) error{
		"serve": serve, "migrate": migrate, "healthcheck": healthcheck,
	}
	action, ok := commands[command]
	if !ok {
		return fmt.Errorf("unknown command %q (use serve, migrate or healthcheck)", command)
	}
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	return action(ctx, cfg, slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel})))
}

func migrate(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	n, err := postgres.Migrate(ctx, pool, migrations.FS)
	if err != nil {
		return err
	}
	loaded, err := postgres.LoadPlaces(ctx, pool, placedata.Load)
	if err != nil {
		return err
	}
	log.Info("database is up to date", "applied", n, "places added", loaded)
	return nil
}

func healthcheck(ctx context.Context, cfg config.Config, _ *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/api/health", cfg.Port), nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return errors.New("the server is not healthy: " + res.Status)
	}
	return nil
}
