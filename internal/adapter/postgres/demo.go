package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matchy/internal/domain"
)

// AddDemo adds the demo profiles whose username is still free, all or none, and
// returns how many it added.
func AddDemo(ctx context.Context, pool *pgxpool.Pool, people []domain.Profile, now time.Time) (int, error) {
	added := 0
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		for _, p := range people {
			a := p.Account
			rows, err := tx.Query(ctx, `
				INSERT INTO users (username, email, first_name, last_name, birth_date, password_hash, confirmed_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING RETURNING id::text`,
				a.Username, a.Email, a.FirstName, a.LastName, a.BirthDate, a.PasswordHash, now)
			if err != nil {
				return err
			}
			ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				return err
			}
			if len(ids) == 0 {
				continue // Already there.
			}
			if _, err := tx.Exec(ctx, `INSERT INTO profiles (user_id, latitude, longitude, place_id) VALUES ($1, $2, $3, $4)`,
				ids[0], p.Location.Point.Latitude, p.Location.Point.Longitude, p.Location.Place.ID); err != nil {
				return err
			}
			if err := saveDetails(ctx, tx, ids[0], p.Details); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO photos (id, user_id, position)
				SELECT id::uuid, $1, position FROM unnest($2::text[]) WITH ORDINALITY AS p (id, position)`,
				ids[0], p.PhotoIDs); err != nil {
				return err
			}
			added++
		}
		return nil
	})
	return added, err
}

// ExistingPhotos returns which of these pictures belong to a profile.
func ExistingPhotos(ctx context.Context, pool *pgxpool.Pool, ids []string) (map[string]bool, error) {
	rows, err := pool.Query(ctx, `SELECT id::text FROM photos WHERE id = ANY($1::text[]::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	found, err := pgx.CollectRows(rows, pgx.RowTo[string])
	existing := map[string]bool{}
	for _, id := range found {
		existing[id] = true
	}
	return existing, err
}
