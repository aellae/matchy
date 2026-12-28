package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// Profiles implements port.Profiles.
type Profiles struct{ Pool *pgxpool.Pool }

var _ port.Profiles = Profiles{}

// Get implements port.Profiles.
func (s Profiles) Get(ctx context.Context, accountID string) (domain.Profile, error) {
	var p domain.Profile
	var placeID *int
	var lat, lon *float64
	var name, region, country *string
	var gps bool
	a := &p.Account
	err := s.Pool.QueryRow(ctx, `
		SELECT `+accountColumns+`, COALESCE(p.gender, ''), p.bio,
			p.latitude, p.longitude, p.gps_consent_at IS NOT NULL, p.map_consent_at IS NOT NULL, pl.id, pl.name, pl.region, pl.country,
			p.min_age, p.max_age, p.max_km,
			ARRAY(SELECT gender FROM profile_seeks WHERE user_id = u.id ORDER BY gender),
			ARRAY(SELECT t.name FROM profile_tags pt JOIN tags t ON t.id = pt.tag_id WHERE pt.user_id = u.id ORDER BY t.name),
			ARRAY(SELECT id::text FROM photos WHERE user_id = u.id ORDER BY position, id),
			`+fameColumns+`
		FROM users u JOIN profiles p ON p.user_id = u.id LEFT JOIN places pl ON pl.id = p.place_id
		WHERE u.id = $1`, accountID).Scan(
		&a.ID, &a.Username, &a.Email, &a.FirstName, &a.LastName, &a.BirthDate, &a.PasswordHash, &a.Confirmed,
		&p.Details.Gender, &p.Details.Bio, &lat, &lon, &gps, &p.Mapped, &placeID, &name, &region, &country,
		&p.Preferences.MinAge, &p.Preferences.MaxAge, &p.Preferences.MaxKm,
		&p.Details.Seeks, &p.Details.Tags, &p.PhotoIDs, &p.Squishers, &p.Visitors)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, errNoAccount
	}
	if err != nil {
		return p, err
	}
	if placeID != nil {
		p.Location = &domain.Location{Point: domain.Point{Latitude: *lat, Longitude: *lon}, GPS: gps,
			Place: domain.Place{ID: *placeID, Name: *name, Region: *region, Country: *country}}
	}
	return p, nil
}

// SaveDetails implements port.Profiles.
func (s Profiles) SaveDetails(ctx context.Context, accountID string, d domain.Details) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error { return saveDetails(ctx, tx, accountID, d) })
}

func saveDetails(ctx context.Context, tx pgx.Tx, accountID string, d domain.Details) error {
	// This also locks the row, so that two saves can't mix their lists.
	if _, err := tx.Exec(ctx, `UPDATE profiles SET gender = $2, bio = $3 WHERE user_id = $1`,
		accountID, d.Gender, d.Bio); err != nil {
		return err
	}
	seeks := make([]string, len(d.Seeks))
	for i, g := range d.Seeks {
		seeks[i] = string(g)
	}
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`DELETE FROM profile_seeks WHERE user_id = $1`, []any{accountID}},
		{`INSERT INTO profile_seeks (user_id, gender) SELECT $1, unnest($2::text[])`, []any{accountID, seeks}},
		{`DELETE FROM profile_tags WHERE user_id = $1`, []any{accountID}},
		// Sorted, so that two people adding the same new tags can't deadlock.
		{`INSERT INTO tags (name) SELECT unnest($1::text[]) ORDER BY 1 ON CONFLICT DO NOTHING`, []any{d.Tags}},
		{`INSERT INTO profile_tags (user_id, tag_id) SELECT $1, id FROM tags WHERE name = ANY($2::text[])`, []any{accountID, d.Tags}},
	} {
		if _, err := tx.Exec(ctx, q.sql, q.args...); err != nil {
			return err
		}
	}
	return nil
}

// SavePreferences implements port.Profiles.
func (s Profiles) SavePreferences(ctx context.Context, accountID string, p domain.Preferences) error {
	_, err := s.Pool.Exec(ctx, `UPDATE profiles SET min_age = $2, max_age = $3, max_km = $4 WHERE user_id = $1`,
		accountID, p.MinAge, p.MaxAge, p.MaxKm)
	return err
}

// SaveLocation implements port.Profiles.
func (s Profiles) SaveLocation(ctx context.Context, accountID string, l domain.Location, consent *time.Time) error {
	_, err := s.Pool.Exec(ctx, `UPDATE profiles SET latitude = $2, longitude = $3, place_id = $4, gps_consent_at = $5
		WHERE user_id = $1`, accountID, l.Point.Latitude, l.Point.Longitude, l.Place.ID, consent)
	return err
}

// RemoveLocation implements port.Profiles.
func (s Profiles) RemoveLocation(ctx context.Context, accountID string) error {
	_, err := s.Pool.Exec(ctx, `UPDATE profiles SET latitude = NULL, longitude = NULL, place_id = NULL, gps_consent_at = NULL, map_consent_at = NULL
		WHERE user_id = $1`, accountID)
	return err
}

// SaveMapConsent implements port.Profiles.
func (s Profiles) SaveMapConsent(ctx context.Context, accountID string, consent *time.Time) (bool, error) {
	done, err := s.Pool.Exec(ctx, `UPDATE profiles SET map_consent_at = $2
		WHERE user_id = $1 AND ($2::timestamptz IS NULL OR place_id IS NOT NULL)`, accountID, consent)
	return done.RowsAffected() > 0, err
}

// AddPhoto implements port.Profiles.
func (s Profiles) AddPhoto(ctx context.Context, accountID, photoID string) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		// Uploads of one person wait for each other here, so the count is right.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM profiles WHERE user_id = $1 FOR UPDATE`, accountID); err != nil {
			return err
		}
		done, err := tx.Exec(ctx, `
			INSERT INTO photos (id, user_id, position)
			SELECT $2, $1, COALESCE(max(position), 0) + 1 FROM photos WHERE user_id = $1 HAVING count(*) < $3`,
			accountID, photoID, domain.MaxPhotos)
		if err == nil && done.RowsAffected() == 0 {
			return port.ErrTooManyPhotos
		}
		return err
	})
}

var errNoPhoto = domain.NewError(domain.KindNotFound, "This picture does not exist.")

// RemovePhoto implements port.Profiles.
func (s Profiles) RemovePhoto(ctx context.Context, accountID, photoID string) error {
	done, err := s.Pool.Exec(ctx, `DELETE FROM photos WHERE user_id = $1 AND id::text = $2`, accountID, photoID)
	if err == nil && done.RowsAffected() == 0 {
		return errNoPhoto
	}
	return err
}

// SetMainPhoto implements port.Profiles.
func (s Profiles) SetMainPhoto(ctx context.Context, accountID, photoID string) error {
	done, err := s.Pool.Exec(ctx, `
		UPDATE photos SET position = (SELECT min(position) - 1 FROM photos WHERE user_id = $1)
		WHERE user_id = $1 AND id::text = $2`, accountID, photoID)
	if err == nil && done.RowsAffected() == 0 {
		return errNoPhoto
	}
	return err
}

// OrderPhotos implements port.Profiles.
func (s Profiles) OrderPhotos(ctx context.Context, accountID string, ids []string) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		// The same lock as for adding one.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM profiles WHERE user_id = $1 FOR UPDATE`, accountID); err != nil {
			return err
		}
		var same bool
		if err := tx.QueryRow(ctx, `SELECT ARRAY(SELECT id::text FROM photos WHERE user_id = $1 ORDER BY 1)
			= ARRAY(SELECT unnest($2::text[]) ORDER BY 1)`, accountID, ids).Scan(&same); err != nil {
			return err
		}
		if !same {
			return port.ErrOtherPhotos
		}
		_, err := tx.Exec(ctx, `UPDATE photos SET position = o.position
			FROM unnest($2::text[]) WITH ORDINALITY AS o (id, position) WHERE photos.user_id = $1 AND photos.id::text = o.id`, accountID, ids)
		return err
	})
}

// ReplacePhoto implements port.Profiles.
func (s Profiles) ReplacePhoto(ctx context.Context, accountID, oldID, newID string) error {
	done, err := s.Pool.Exec(ctx, `UPDATE photos SET id = $3 WHERE user_id = $1 AND id::text = $2`, accountID, oldID, newID)
	if err == nil && done.RowsAffected() == 0 {
		return errNoPhoto
	}
	return err
}

// MaySeePhoto implements port.Profiles.
func (s Profiles) MaySeePhoto(ctx context.Context, viewerID, photoID string) (bool, error) {
	var ok bool
	err := s.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT FROM photos ph WHERE ph.id = $2::text::uuid
		AND NOT `+blocked("$1", "ph.user_id")+`)`, viewerID, photoID).Scan(&ok)
	return ok, err
}

// startsWith builds a LIKE pattern in which the text itself has no wildcards.
func startsWith(text string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text) + "%"
}

// SearchTags implements port.Profiles.
func (s Profiles) SearchTags(ctx context.Context, prefix string, limit int) ([]string, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT t.name FROM tags t JOIN profile_tags pt ON pt.tag_id = t.id
		WHERE t.name LIKE $1 GROUP BY t.id ORDER BY count(*) DESC, t.name LIMIT $2`, startsWith(prefix), limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

const placeColumns = `pl.id, pl.name, pl.region, pl.country, pl.latitude, pl.longitude`

func scanPlace(row pgx.CollectableRow) (domain.Place, error) {
	var p domain.Place
	err := row.Scan(&p.ID, &p.Name, &p.Region, &p.Country, &p.Point.Latitude, &p.Point.Longitude)
	return p, err
}

// SearchPlaces implements port.Profiles. A complete name comes before a longer
// one: "nice" means Nice, and not a bigger city that starts the same way.
func (s Profiles) SearchPlaces(ctx context.Context, prefix string, limit int) ([]domain.Place, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT `+placeColumns+`
		FROM (SELECT place_id, bool_or(name = $2) AS exact FROM place_names WHERE name LIKE $1 GROUP BY place_id) n
		JOIN places pl ON pl.id = n.place_id
		ORDER BY n.exact DESC, pl.population DESC, pl.id LIMIT $3`, startsWith(prefix), prefix, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanPlace)
}

func (s Profiles) onePlace(ctx context.Context, query string, args ...any) (domain.Place, error) {
	rows, err := s.Pool.Query(ctx, query, args...)
	if err != nil {
		return domain.Place{}, err
	}
	place, err := pgx.CollectExactlyOneRow(rows, scanPlace)
	if errors.Is(err, pgx.ErrNoRows) {
		return place, domain.NewError(domain.KindNotFound, "We don't know this place. Choose one from the list.")
	}
	return place, err
}

// Place implements port.Profiles.
func (s Profiles) Place(ctx context.Context, id int) (domain.Place, error) {
	// As a bigint, or a number too large for the column would be an error.
	return s.onePlace(ctx, `SELECT `+placeColumns+` FROM places pl WHERE pl.id = $1::bigint`, id)
}

// NearestPlace implements port.Profiles. It looks close by first, where the
// index makes it fast, and at the whole world only for someone far out at sea.
func (s Profiles) NearestPlace(ctx context.Context, at domain.Point) (domain.Place, error) {
	const nearest = `SELECT ` + placeColumns + ` FROM places pl WHERE pl.latitude BETWEEN $1::float8 - $3 AND $1::float8 + $3
		ORDER BY power(pl.latitude - $1, 2) + power(
			(180 - abs(180 - abs(pl.longitude - $2::float8))) * cos(radians($1)), 2) LIMIT 1`
	place, err := s.onePlace(ctx, nearest, at.Latitude, at.Longitude, 0.5)
	if err != nil && !domain.IsKind(err, domain.KindNotFound) {
		return place, err
	}
	if err == nil && domain.Kilometres(at, place.Point) < 50 {
		return place, nil
	}
	return s.onePlace(ctx, nearest, at.Latitude, at.Longitude, 180)
}

// LoadPlaces fills the table of places if it is empty.
func LoadPlaces(ctx context.Context, pool *pgxpool.Pool, load func() ([]domain.Place, error)) (int, error) {
	var filled bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT FROM places)`).Scan(&filled); err != nil || filled {
		return 0, err
	}
	places, err := load()
	if err != nil {
		return 0, err
	}
	var rows, names [][]any
	for _, p := range places {
		rows = append(rows, []any{p.ID, p.Name, p.Region, p.Country, p.Point.Latitude, p.Point.Longitude, p.Population, p.District})
		for _, name := range p.SearchNames {
			names = append(names, []any{name, p.ID})
		}
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"places"}, []string{"id", "name", "region", "country",
			"latitude", "longitude", "population", "district"}, pgx.CopyFromRows(rows)); err != nil {
			return err
		}
		_, err := tx.CopyFrom(ctx, pgx.Identifier{"place_names"}, []string{"name", "place_id"}, pgx.CopyFromRows(names))
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("loading places: %w", err)
	}
	// Fresh statistics, so that the first searches already use the indexes.
	_, err = pool.Exec(ctx, `ANALYZE places, place_names`)
	return len(places), err
}
