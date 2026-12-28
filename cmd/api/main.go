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

	"matchy/internal/adapter/httpapi"
	"matchy/internal/adapter/mailer"
	"matchy/internal/adapter/oauth"
	"matchy/internal/adapter/photos"
	"matchy/internal/adapter/postgres"
	"matchy/internal/adapter/realtime"
	"matchy/internal/platform/config"
	"matchy/internal/platform/password"
	"matchy/internal/platform/placedata"
	"matchy/internal/platform/wordlist"
	"matchy/internal/usecase"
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

// serve chooses the concrete parts and connects them. Everything below it only
// sees what it is given.
func serve(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := postgres.CheckMigrated(ctx, pool, migrations.FS); err != nil {
		return err
	}

	words, err := wordlist.Load()
	if err != nil {
		return err
	}
	mail := mailer.New(mailer.Options{
		Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser, Pass: cfg.SMTPPass,
		From: cfg.MailFrom, BaseURL: cfg.BaseURL, Log: log,
	})
	peopleStore := postgres.People{Pool: pool}
	hub := realtime.New(realtime.Options{
		Log: log, BaseURL: cfg.BaseURL, Now: time.Now, Encode: httpapi.EncodeEvent, Seen: peopleStore.SaveLastSeen,
	})
	accounts := &usecase.Accounts{
		Store: postgres.Accounts{Pool: pool}, Mail: mail, Live: hub, Passwords: password.New(),
		Common: words.Contains, Now: time.Now,
	}
	logins := &usecase.Logins{Store: postgres.Logins{Pool: pool}, Accounts: accounts, OAuth: oauth.New(oauth.Options{
		BaseURL: cfg.BaseURL, FortyTwoURL: cfg.FortyTwoURL,
		FortyTwo: oauth.Credentials{ID: cfg.FortyTwoID, Secret: cfg.FortyTwoSecret},
		Google:   oauth.Credentials{ID: cfg.GoogleID, Secret: cfg.GoogleSecret},
	})}
	files, err := photos.New(cfg.UploadDir)
	if err != nil {
		return fmt.Errorf("opening UPLOAD_DIR: %w", err)
	}
	profiles := &usecase.Profiles{Store: postgres.Profiles{Pool: pool}, Files: files, Now: time.Now, Log: log}
	people := &usecase.People{
		Store: peopleStore, Profiles: postgres.Profiles{Pool: pool}, News: postgres.Notifications{Pool: pool}, Live: hub, Now: time.Now,
	}
	go cleanUp(ctx, accounts, log)

	srv := &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.Port),
		Handler: httpapi.New(httpapi.Options{
			Dates: &usecase.Dates{Store: postgres.Dates{Pool: pool}, People: people},
			Calls: &usecase.Calls{People: people, TURNURL: cfg.TURNURL, TURNSecret: cfg.TURNSecret},
			Log:   log, BaseURL: cfg.BaseURL, RateLimitScale: cfg.RateLimitScale, Accounts: accounts, Profiles: profiles, People: people, Hub: hub, Logins: logins, Chats: &usecase.Chats{Store: postgres.Chats{Pool: pool}, People: people}, Now: time.Now,
			Web: os.DirFS(cfg.WebDir), Ping: pool.Ping,
		}),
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
	hub.Close(stopCtx)
	err = srv.Shutdown(stopCtx)
	mail.Close(stopCtx)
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
