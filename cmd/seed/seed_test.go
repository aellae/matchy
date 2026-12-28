package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"matchy/internal/adapter/photos"
	"matchy/internal/adapter/postgres"
	"matchy/internal/adapter/postgres/pgtest"
	"matchy/internal/domain"
	passwords "matchy/internal/platform/password"
	"matchy/internal/platform/placedata"
	"matchy/migrations"
)

func nothingCommon(string) bool { return false }

func places(t *testing.T) []domain.Place {
	t.Helper()
	all, err := placedata.Load()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func TestPeople(t *testing.T) {
	world := places(t)
	// 29 February is the hardest day for ages.
	for _, now := range []time.Time{
		time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC), time.Date(2028, 2, 29, 12, 0, 0, 0, time.UTC),
	} {
		all, err := people(population, now, world, nothingCommon)
		if err != nil {
			t.Fatal(err)
		}
		seen, kinds := map[string]bool{}, map[string]int{}
		for _, p := range all {
			for _, v := range []string{p.Account.Username, p.Account.FirstName + " " + p.Account.LastName, p.Details.Bio} {
				if seen[v] {
					t.Errorf("%q appears twice", v)
				}
				seen[v] = true
			}
			if missing := p.Missing(); len(missing) > 0 {
				t.Errorf("%s misses %v", p.Account.Username, missing)
			}
			kinds[string(p.Details.Gender)]++
			if len(p.Details.Seeks) == 0 {
				kinds["open to everyone"]++
			}
			if len(p.PhotoIDs) == 0 {
				kinds["no picture"]++
			}
		}
		if len(all) != 600 {
			t.Errorf("%d people", len(all))
		}
		for _, kind := range []string{"woman", "man", "non-binary", "open to everyone", "no picture"} {
			if kinds[kind] < 10 {
				t.Errorf("only %d of %s", kinds[kind], kind)
			}
		}
	}
}

func TestSeed(t *testing.T) {
	ctx, now := context.Background(), time.Now()
	pool := pgtest.New(t)
	if _, err := postgres.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.LoadPlaces(ctx, pool, placedata.Load); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	files, err := photos.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	first, err := seed(ctx, pool, files, 30, now)
	if err != nil {
		t.Fatal(err)
	}
	if first.profiles != 30 || first.pictures < 30 {
		t.Errorf("the first run added %+v", first)
	}

	// The database and the domain must agree about who fits.
	all, err := people(30, now, places(t), nothingCommon)
	if err != nil {
		t.Fatal(err)
	}
	for _, me := range all {
		a, err := postgres.Accounts{Pool: pool}.ByUsername(ctx, me.Account.Username)
		if err != nil {
			t.Fatal(err)
		}
		found, err := postgres.People{Pool: pool}.Candidates(ctx, a.ID, true)
		if err != nil {
			t.Fatal(err)
		}
		fits := map[string]bool{}
		for _, c := range found {
			fits[c.Username] = true
		}
		for _, other := range all {
			want := me.Account.Username != other.Account.Username && me.Details.WouldMeet(other.Details)
			if fits[other.Account.Username] != want {
				t.Errorf("%v and %v: the database says %v", me.Details, other.Details, !want)
			}
		}
	}

	// A second run repairs, and never doubles.
	stored, err := filepath.Glob(filepath.Join(dir, "*.jpg"))
	if err != nil || len(stored) != first.pictures {
		t.Fatalf("%d files, error %v", len(stored), err)
	}
	if err := os.Remove(stored[0]); err != nil {
		t.Fatal(err)
	}
	again, err := seed(ctx, pool, files, 30, now.AddDate(0, 1, 0))
	if err != nil || again.profiles != 0 || again.pictures != 1 {
		t.Errorf("the second run added %+v, error %v", again, err)
	}

	account, err := postgres.Accounts{Pool: pool}.ByUsername(ctx, first.examples[0])
	if err != nil || !account.Confirmed || !passwords.New().Matches(password, account.PasswordHash) {
		t.Errorf("a demo account can't sign in: %v", err)
	}
	profile, err := postgres.Profiles{Pool: pool}.Get(ctx, account.ID)
	if err != nil || len(profile.Missing()) > 0 || domain.Age(profile.Account.BirthDate, now) < domain.MinimumAge {
		t.Errorf("a stored demo profile: %+v, error %v", profile, err)
	}
}

func TestNeverOnARealSite(t *testing.T) {
	if allowed("https://matchy.example") == nil || allowed("http://localhost:3042") != nil {
		t.Error("the seed must refuse https, and only that")
	}
}
