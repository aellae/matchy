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

// AddDemoToMap puts two in three demo people on the map.
func AddDemoToMap(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	_, err := pool.Exec(ctx, `UPDATE profiles p SET map_consent_at = $1 FROM users u
		WHERE u.id = p.user_id AND u.email LIKE '%@demo.example' AND p.place_id IS NOT NULL
			AND p.map_consent_at IS NULL AND ascii(right(md5(u.username::text), 1)) % 3 > 0`, now)
	return err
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

// DemoVisit is one demo person looking at another, and perhaps squishing them.
type DemoVisit struct {
	From, To string // Usernames.
	Squish   bool
	Ago      time.Duration
}

// AddDemoVisits adds the visits that never happened yet. A squish is only added
// along with its visit, so one that was taken back stays that way.
func AddDemoVisits(ctx context.Context, pool *pgxpool.Pool, visits []DemoVisit, now time.Time) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, v := range visits {
			batch.Queue(`
				WITH visit AS (
					INSERT INTO visits (visitor_id, visited_id, visited_at)
					SELECT a.id, b.id, $3 FROM users a, users b
					WHERE a.username = $1 AND b.username = $2 AND a.email LIKE '%@demo.example' AND b.email LIKE '%@demo.example'
						AND NOT EXISTS (SELECT FROM visits WHERE visitor_id = a.id AND visited_id = b.id)
					RETURNING visitor_id, visited_id, visited_at)
				INSERT INTO squishes SELECT * FROM visit WHERE $4 ON CONFLICT DO NOTHING`,
				v.From, v.To, now.Add(-v.Ago), v.Squish)
		}
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE profiles p SET last_seen_at = (SELECT max(visited_at) FROM visits WHERE visitor_id = p.user_id)
			FROM users u WHERE u.id = p.user_id AND u.email LIKE '%@demo.example' AND p.last_seen_at IS NULL`)
		return err
	})
}
