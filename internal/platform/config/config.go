// Package config reads and checks the settings in the environment. A wrong
// setting stops the server at startup, with every problem listed.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
)

// Config is the validated configuration of one process.
type Config struct {
	Port int
	// BaseURL is the public address, without a trailing slash.
	BaseURL     string
	DatabaseURL string
	// WebDir holds the built client.
	WebDir string
	// UploadDir holds the pictures of the users.
	UploadDir string
	LogLevel  slog.Level
	// RateLimitScale multiplies every rate limit. Only for browser tests, which
	// all come from one address.
	RateLimitScale int

	// Without an id and a secret, people can't sign in with that site.
	FortyTwoID, FortyTwoSecret, GoogleID, GoogleSecret string
	FortyTwoURL                                        string

	// TURNURL is an optional relay for calls, and TURNSecret the secret shared
	// with it.
	TURNURL, TURNSecret string

	SMTPHost, SMTPUser, SMTPPass string
	SMTPPort                     int
	MailFrom                     mail.Address
}

// Load reads the configuration through getenv, normally os.Getenv.
func Load(getenv func(string) string) (Config, error) {
	get := func(key, fallback string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return fallback
	}
	var errs []error
	cfg := Config{
		DatabaseURL: get("DATABASE_URL", ""),
		WebDir:      get("WEB_DIR", "web/dist"),
		UploadDir:   get("UPLOAD_DIR", "data/uploads"),
		FortyTwoID:  get("OAUTH_42_ID", ""), FortyTwoSecret: get("OAUTH_42_SECRET", ""),
		GoogleID: get("OAUTH_GOOGLE_ID", ""), GoogleSecret: get("OAUTH_GOOGLE_SECRET", ""),
		FortyTwoURL: strings.TrimRight(get("OAUTH_42_URL", "https://api.intra.42.fr"), "/"),
		TURNURL:     get("TURN_URL", ""), TURNSecret: get("TURN_SECRET", ""),
		SMTPHost: get("SMTP_HOST", "localhost"),
		SMTPUser: get("SMTP_USER", ""),
		SMTPPass: get("SMTP_PASS", ""),
	}

	// Error messages never repeat DATABASE_URL: it contains a password.
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}

	if (cfg.TURNURL == "") != (cfg.TURNSecret == "") {
		errs = append(errs, errors.New("TURN_URL and TURN_SECRET belong together"))
	}
	if u := cfg.TURNURL; u != "" && !strings.HasPrefix(u, "turn:") && !strings.HasPrefix(u, "turns:") {
		errs = append(errs, errors.New("TURN_URL must look like turn:turn.example.com:3478"))
	}

	number := func(key, fallback string) int {
		n, err := strconv.Atoi(get(key, fallback))
		if err != nil || n < 1 || n > 65535 {
			errs = append(errs, errors.New(key+" must be a number from 1 to 65535"))
		}
		return n
	}
	cfg.Port = number("PORT", "3042")
	cfg.SMTPPort = number("SMTP_PORT", "1026")

	cfg.RateLimitScale = number("RATE_LIMIT_SCALE", "1")

	from, err := mail.ParseAddress(get("MAIL_FROM", "Matchy <no-reply@matchy.local>"))
	if err != nil {
		errs = append(errs, errors.New("MAIL_FROM must look like Matchy <no-reply@example.com>"))
	} else {
		cfg.MailFrom = *from
	}

	base, err := url.Parse(get("BASE_URL", fmt.Sprintf("http://localhost:%d", cfg.Port)))
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" ||
		strings.Trim(base.Path, "/") != "" || base.RawQuery != "" || base.Fragment != "" || base.User != nil {
		errs = append(errs, errors.New("BASE_URL must look like https://example.com, without a path"))
	} else {
		cfg.BaseURL = base.Scheme + "://" + base.Host
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(get("LOG_LEVEL", "info"))); err != nil {
		errs = append(errs, errors.New("LOG_LEVEL must be debug, info, warn or error"))
	}
	return cfg, errors.Join(errs...)
}
