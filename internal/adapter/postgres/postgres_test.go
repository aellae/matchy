package postgres_test

import (
	"context"
	"io/fs"
	"strings"
	"testing"

	"matchy/internal/adapter/postgres"
	"matchy/internal/adapter/postgres/pgtest"
	"matchy/migrations"
)

func TestMigrate(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.New(t)

	if err := postgres.CheckMigrated(ctx, pool, migrations.FS); err == nil {
		t.Error("an empty database should be reported as missing migrations")
	}
	files, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	n, err := postgres.Migrate(ctx, pool, migrations.FS)
	if err != nil || n != len(files) {
		t.Fatalf("applied %d of %d migrations, error %v", n, len(files), err)
	}
	if n, err = postgres.Migrate(ctx, pool, migrations.FS); err != nil || n != 0 {
		t.Errorf("a second run should do nothing, applied %d, error %v", n, err)
	}
	if err := postgres.CheckMigrated(ctx, pool, migrations.FS); err != nil {
		t.Error(err)
	}
	var same bool
	if err := pool.QueryRow(ctx, "SELECT 'Mochi'::citext = 'mochi'::citext").Scan(&same); err != nil || !same {
		t.Errorf("citext should ignore case: %v, error %v", same, err)
	}
}

func TestOpenNeverRepeatsThePassword(t *testing.T) {
	for _, url := range []string{
		"postgres://matchy:hunter2@localhost:notaport/matchy",
		"postgres://matchy:hunter2@127.0.0.1:1/matchy",
	} {
		_, err := postgres.Open(context.Background(), url)
		if err == nil {
			t.Fatal("expected an error")
		}
		if strings.Contains(err.Error(), "hunter2") {
			t.Errorf("the password leaked: %v", err)
		}
	}
}
