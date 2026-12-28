package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"matchy/internal/adapter/postgres"
	"matchy/internal/platform/config"
	"matchy/internal/usecase"
	"matchy/migrations"
)

// serve runs the web server until ctx ends, then lets work in progress finish.
func serve(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := postgres.CheckMigrated(ctx, pool, migrations.FS); err != nil {
		return err
	}
	app, err := wire(cfg, log, pool)
	if err != nil {
		return err
	}
	go cleanUp(ctx, app.accounts, log)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: app.handler,
		// Slow or idle connections must not pile up.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Info("Matchy is ready", "url", cfg.BaseURL, "port", cfg.Port)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	log.Info("stopping")
	// ctx is already cancelled, so requests in progress get their own deadline.
	stopCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	app.hub.Close(stopCtx)
	err = srv.Shutdown(stopCtx)
	app.mail.Close(stopCtx)
	return err
}

// cleanUp removes expired data now and then every hour.
func cleanUp(ctx context.Context, accounts *usecase.Accounts, log *slog.Logger) {
	hourly := time.NewTicker(time.Hour)
	defer hourly.Stop()
	for {
		if err := accounts.CleanUp(ctx); err != nil && ctx.Err() == nil {
			log.Error("removing expired data", "error", err)
		}
		select {
		case <-hourly.C:
		case <-ctx.Done():
			return
		}
	}
}
