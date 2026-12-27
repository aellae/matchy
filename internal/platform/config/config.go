// Package config reads and checks the settings in the environment. A wrong
// setting stops the server at startup, with every problem listed.
package config

import (
	"errors"
	"fmt"
	"log/slog"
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
	WebDir   string
	LogLevel slog.Level
}

// HTTPS reports whether users reach the site over HTTPS.
func (c Config) HTTPS() bool { return strings.HasPrefix(c.BaseURL, "https://") }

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
	}

	// Error messages never repeat DATABASE_URL: it contains a password.
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}

	port, err := strconv.Atoi(get("PORT", "3042"))
	if err != nil || port < 1 || port > 65535 {
		errs = append(errs, errors.New("PORT must be a number from 1 to 65535"))
	}
	cfg.Port = port

	base, err := url.Parse(get("BASE_URL", fmt.Sprintf("http://localhost:%d", port)))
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
