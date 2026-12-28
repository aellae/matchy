package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// People implements port.People.
type People struct{ Pool *pgxpool.Pool }

var _ port.People = People{}

// blocked says whether there is a block between two people, in any direction.
func blocked(a, b string) string {
	return `EXISTS (SELECT FROM blocks WHERE (blocker_id, blocked_id) IN ((` + a + `, ` + b + `), (` + b + `, ` + a + `)))`
}

// fameColumns counts who squished and who visited u. Each person counts once,
// and pairs with a block are left out.
var fameColumns = `
	(SELECT count(*) FROM squishes s WHERE s.squished_id = u.id AND NOT ` + blocked("s.squisher_id", "u.id") + `),
	(SELECT count(DISTINCT v.visitor_id) FROM visits v WHERE v.visited_id = u.id AND NOT ` + blocked("v.visitor_id", "u.id") + `)`

// candidateColumns needs users u, profiles p and places pl, and the viewer as $1.
var candidateColumns = `u.id::text, u.username::text, u.first_name, u.birth_date, COALESCE(p.gender, ''),
	COALESCE(pl.id, 0), COALESCE(pl.name, ''), COALESCE(pl.region, ''), COALESCE(pl.country, ''),
	COALESCE(pl.latitude, 0), COALESCE(pl.longitude, 0),
	COALESCE((SELECT id::text FROM photos WHERE user_id = u.id ORDER BY position, id LIMIT 1), ''),
	ARRAY(SELECT t.name FROM profile_tags pt JOIN tags t ON t.id = pt.tag_id WHERE pt.user_id = u.id ORDER BY t.name),
	` + fameColumns + `,
	EXISTS (SELECT FROM squishes WHERE squisher_id = $1 AND squished_id = u.id),
	EXISTS (SELECT FROM squishes WHERE squisher_id = u.id AND squished_id = $1),
	p.map_consent_at IS NOT NULL, p.map_north_km, p.map_east_km`

func candidateFields(c *domain.Candidate) []any {
	return []any{&c.ID, &c.Username, &c.FirstName, &c.BirthDate, &c.Gender,
		&c.Place.ID, &c.Place.Name, &c.Place.Region, &c.Place.Country, &c.Place.Point.Latitude, &c.Place.Point.Longitude,
		&c.PhotoID, &c.Tags, &c.Squishers, &c.Visitors, &c.Squished, &c.SquishedYou,
		&c.Mapped, &c.Shift.NorthKm, &c.Shift.EastKm}
}

// complete is the same rule as Profile.Missing.
const complete = `u.confirmed_at IS NOT NULL AND p.gender IS NOT NULL AND p.bio <> '' AND p.place_id IS NOT NULL
	AND EXISTS (SELECT FROM profile_tags WHERE user_id = u.id)`

// Candidates implements port.People.
func (s People) Candidates(ctx context.Context, viewerID string, withSquished bool) ([]domain.Candidate, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT `+candidateColumns+`
		FROM users u JOIN profiles p ON p.user_id = u.id JOIN places pl ON pl.id = p.place_id
			JOIN profiles me ON me.user_id = $1
		WHERE u.id <> $1 AND `+complete+`
			-- They fit what I look for. No row means everyone.
			AND (NOT EXISTS (SELECT FROM profile_seeks WHERE user_id = $1)
				OR EXISTS (SELECT FROM profile_seeks WHERE user_id = $1 AND gender = p.gender))
			-- I fit what they look for.
			AND (NOT EXISTS (SELECT FROM profile_seeks WHERE user_id = u.id)
				OR EXISTS (SELECT FROM profile_seeks WHERE user_id = u.id AND gender = me.gender))
			AND NOT `+blocked("$1", "u.id")+`
			AND ($2 OR NOT EXISTS (SELECT FROM squishes WHERE squisher_id = $1 AND squished_id = u.id))`,
		viewerID, withSquished)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Candidate, error) {
		var c domain.Candidate
		return c, row.Scan(candidateFields(&c)...)
	})
}
