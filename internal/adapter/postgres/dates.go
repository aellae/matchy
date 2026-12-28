package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// Dates implements port.Dates.
type Dates struct{ Pool *pgxpool.Pool }

var _ port.Dates = Dates{}

const dateColumns = `d.id, d.proposer_id = $1, d.place, d.starts_at, d.time_zone, d.status, d.revision`

func dateFields(d *domain.Date) []any {
	return []any{&d.ID, &d.Mine, &d.Place, &d.StartsAt, &d.Zone, &d.Status, &d.Revision}
}

// datesBetween reads the dates of two people that are still ahead.
func datesBetween(ctx context.Context, tx pgx.Tx, actorID, otherID string, now time.Time) ([]domain.Date, error) {
	rows, err := tx.Query(ctx, `SELECT `+dateColumns+` FROM dates d
		WHERE (d.proposer_id, d.invited_id) IN (($1, $2), ($2, $1)) AND d.starts_at > $3`, actorID, otherID, now)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Date, error) {
		var d domain.Date
		return d, row.Scan(dateFields(&d)...)
	})
}

// saveDate adds a date, or changes the one with the same id.
func saveDate(ctx context.Context, tx pgx.Tx, actorID, otherID string, d domain.Date) error {
	from, to := actorID, otherID
	if !d.Mine {
		from, to = otherID, actorID
	}
	if d.ID == 0 {
		_, err := tx.Exec(ctx, `INSERT INTO dates (proposer_id, invited_id, place, starts_at, time_zone, status, revision)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, from, to, d.Place, d.StartsAt, d.Zone, d.Status, d.Revision)
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE dates SET proposer_id = $2, invited_id = $3, place = $4, starts_at = $5, time_zone = $6,
		status = $7, revision = $8 WHERE id = $1`, d.ID, from, to, d.Place, d.StartsAt, d.Zone, d.Status, d.Revision)
	return err
}

// List implements port.Dates.
func (s Dates) List(ctx context.Context, accountID string, since time.Time) ([]domain.Plan, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT `+dateColumns+`, u.username::text, u.first_name,
			COALESCE((SELECT id::text FROM photos WHERE user_id = u.id ORDER BY position, id LIMIT 1), '')
		FROM dates d JOIN users u ON u.id = CASE WHEN d.proposer_id = $1 THEN d.invited_id ELSE d.proposer_id END
		WHERE $1 IN (d.proposer_id, d.invited_id) AND d.starts_at > $2 AND NOT `+blocked("$1", "u.id")+`
		ORDER BY d.starts_at, d.id LIMIT 200`, accountID, since)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Plan, error) {
		var p domain.Plan
		return p, row.Scan(append(dateFields(&p.Date), &p.Username, &p.FirstName, &p.PhotoID)...)
	})
}
