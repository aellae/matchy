package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"matchy/internal/adapter/httpapi"
	"matchy/internal/adapter/mailer"
	"matchy/internal/adapter/oauth"
	"matchy/internal/adapter/photos"
	"matchy/internal/adapter/postgres"
	"matchy/internal/adapter/realtime"
	"matchy/internal/platform/config"
	"matchy/internal/platform/password"
	"matchy/internal/platform/wordlist"
	"matchy/internal/usecase"
)

// app is what serve needs to run and to stop: the rest is reached through handler.
type app struct {
	handler  http.Handler
	accounts *usecase.Accounts
	hub      *realtime.Hub
	mail     *mailer.Mailer
}

// wire chooses the concrete parts and connects them. Everything below it only
// sees what it is given. It starts from the outside: adapters first, then the
// use cases that need them, then the HTTP routes.
func wire(cfg config.Config, log *slog.Logger, pool *pgxpool.Pool) (*app, error) {
	words, err := wordlist.Load()
	if err != nil {
		return nil, err
	}
	files, err := photos.New(cfg.UploadDir)
	if err != nil {
		return nil, fmt.Errorf("opening UPLOAD_DIR: %w", err)
	}
	peopleStore := postgres.People{Pool: pool}
	profileStore := postgres.Profiles{Pool: pool}
	mail := mailer.New(mailer.Options{
		Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser, Pass: cfg.SMTPPass,
		From: cfg.MailFrom, BaseURL: cfg.BaseURL, Log: log,
	})
	hub := realtime.New(realtime.Options{
		Log: log, BaseURL: cfg.BaseURL, Now: time.Now,
		Encode: httpapi.EncodeEvent, Seen: peopleStore.SaveLastSeen,
	})
	providers := oauth.New(oauth.Options{
		BaseURL: cfg.BaseURL, FortyTwoURL: cfg.FortyTwoURL,
		FortyTwo: oauth.Credentials{ID: cfg.FortyTwoID, Secret: cfg.FortyTwoSecret},
		Google:   oauth.Credentials{ID: cfg.GoogleID, Secret: cfg.GoogleSecret},
	})

	accounts := &usecase.Accounts{
		Store: postgres.Accounts{Pool: pool}, Mail: mail, Live: hub,
		Passwords: password.New(), Common: words.Contains, Now: time.Now,
	}
	people := &usecase.People{
		Store: peopleStore, Profiles: profileStore, News: postgres.Notifications{Pool: pool},
		Live: hub, Now: time.Now,
	}

	handler := httpapi.New(httpapi.Options{
		Log:            log,
		BaseURL:        cfg.BaseURL,
		RateLimitScale: cfg.RateLimitScale,
		Now:            time.Now,
		Web:            os.DirFS(cfg.WebDir),
		Ping:           pool.Ping,
		Hub:            hub,
		Accounts:       accounts,
		People:         people,
		Profiles:       &usecase.Profiles{Store: profileStore, Files: files, Now: time.Now, Log: log},
		Logins:         &usecase.Logins{Store: postgres.Logins{Pool: pool}, Accounts: accounts, OAuth: providers},
		Chats:          &usecase.Chats{Store: postgres.Chats{Pool: pool}, People: people},
		Calls:          &usecase.Calls{People: people, TURNURL: cfg.TURNURL, TURNSecret: cfg.TURNSecret},
		Dates:          &usecase.Dates{Store: postgres.Dates{Pool: pool}, People: people},
	})
	return &app{handler: handler, accounts: accounts, hub: hub, mail: mail}, nil
}
