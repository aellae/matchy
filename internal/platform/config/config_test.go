package config

import (
	"strings"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(map[string]string{"DATABASE_URL": "postgres://db"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 3042 || cfg.BaseURL != "http://localhost:3042" || cfg.MailFrom.Address != "no-reply@matchy.local" {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadCleansBaseURL(t *testing.T) {
	cfg, err := Load(env(map[string]string{"DATABASE_URL": "postgres://db", "BASE_URL": "https://matchy.example/"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseURL != "https://matchy.example" {
		t.Errorf("got %q", cfg.BaseURL)
	}
}

func TestLoadListsEveryProblem(t *testing.T) {
	_, err := Load(env(map[string]string{"PORT": "zero", "BASE_URL": "ftp://x", "LOG_LEVEL": "loud", "SMTP_PORT": "x", "MAIL_FROM": "nobody"}))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{"DATABASE_URL", "PORT", "BASE_URL", "LOG_LEVEL", "SMTP_PORT", "MAIL_FROM"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("%s is missing from: %v", name, err)
		}
	}
}
