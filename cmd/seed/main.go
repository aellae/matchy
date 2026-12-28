// Command seed adds 600 demo profiles, for trying the site and for the
// evaluation. Running it again adds only what is missing.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"matchy/internal/adapter/photos"
	"matchy/internal/adapter/postgres"
	"matchy/internal/domain"
	"matchy/internal/platform/config"
	passwords "matchy/internal/platform/password"
	"matchy/internal/platform/placedata"
	"matchy/internal/platform/wordlist"
	"matchy/migrations"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		stop()
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	if err := allowed(cfg.BaseURL); err != nil {
		return err
	}
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := postgres.CheckMigrated(ctx, pool, migrations.FS); err != nil {
		return err
	}
	files, err := photos.New(cfg.UploadDir)
	if err != nil {
		return fmt.Errorf("opening UPLOAD_DIR: %w", err)
	}
	done, err := seed(ctx, pool, files, population, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("Added %d demo profiles and %d pictures.\n", done.profiles, done.pictures)
	fmt.Printf("Sign in as %s with the password %q.\n", strings.Join(done.examples, ", "), password)
	return nil
}

// allowed refuses a public site: anyone could sign in to the demo accounts.
func allowed(baseURL string) error {
	if strings.HasPrefix(baseURL, "https://") {
		return errors.New("the password of the demo profiles is public, so they never go on a real site (BASE_URL starts with https)")
	}
	return nil
}

type result struct {
	profiles, pictures int
	examples           []string
}

func seed(ctx context.Context, pool *pgxpool.Pool, files *photos.Store, count int, now time.Time) (result, error) {
	var done result
	places, err := placedata.Load()
	if err != nil {
		return done, err
	}
	words, err := wordlist.Load()
	if err != nil {
		return done, err
	}
	all, err := people(count, now, places, words.Contains)
	if err != nil {
		return done, err
	}
	// One hash for everybody. Real accounts each get their own salt, but here
	// the password is public and hashing it 600 times would only take longer.
	hash := passwords.New().Hash(password)
	var ids []string
	for i := range all {
		all[i].Account.PasswordHash = hash
		ids = append(ids, all[i].PhotoIDs...)
	}
	if done.profiles, err = postgres.AddDemo(ctx, pool, all, now); err != nil {
		return done, err
	}

	if err := postgres.AddDemoVisits(ctx, pool, visits(all), now); err != nil {
		return done, err
	}
	if err := postgres.AddDemoToMap(ctx, pool, now); err != nil {
		return done, err
	}

	// The rows come first and the files follow. If this stops halfway, or if the
	// site moves to another folder, the next run draws what is missing.
	wanted, err := postgres.ExistingPhotos(ctx, pool, ids)
	if err != nil {
		return done, err
	}
	art, err := loadPortraits()
	if err != nil {
		return done, err
	}
	for i, p := range all {
		for n, id := range p.PhotoIDs {
			if !wanted[id] {
				continue
			}
			if err := ctx.Err(); err != nil {
				return done, err
			}
			added, err := addPicture(files, art, id, i, n)
			if err != nil {
				return done, fmt.Errorf("picture %d of %s: %w", n+1, p.Account.Username, err)
			}
			if added {
				done.pictures++
			}
		}
	}
	for _, p := range all[:3] {
		done.examples = append(done.examples, p.Account.Username)
	}
	return done, nil
}

func addPicture(files *photos.Store, art portraits, id string, person, n int) (bool, error) {
	f, err := files.Open(id)
	if err == nil {
		return false, f.Close()
	}
	if !domain.IsKind(err, domain.KindNotFound) {
		return false, err
	}
	picture, err := art.draw(person, n)
	if err != nil {
		return false, err
	}
	return true, files.Put(id, bytes.NewReader(picture))
}
