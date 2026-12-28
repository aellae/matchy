package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// relationColumns describes $1 and u: what the first has to do with the second.
var relationColumns = blocked("$1", "u.id") + `,
	EXISTS (SELECT FROM squishes WHERE squisher_id = $1 AND squished_id = u.id),
	EXISTS (SELECT FROM squishes WHERE squisher_id = u.id AND squished_id = $1),
	EXISTS (SELECT FROM mutes WHERE user_id = u.id AND muted_id = $1),
	EXISTS (SELECT FROM reports WHERE reporter_id = $1 AND reported_id = u.id)`

func relationFields(r *domain.Relation) []any {
	return []any{&r.Blocked, &r.Squished, &r.SquishedYou, &r.Muted, &r.Reported}
}

// known keeps out accounts that nobody confirmed or that never had a profile.
const known = `u.confirmed_at IS NOT NULL AND p.gender IS NOT NULL`

// Look implements port.People.
func (s People) Look(ctx context.Context, viewerID, username string) (domain.Stranger, error) {
	var p domain.Stranger
	fields := append(candidateFields(&p.Candidate), &p.LastName, &p.Bio, &p.LastSeen, &p.Seeks, &p.PhotoIDs)
	err := s.Pool.QueryRow(ctx, `
		SELECT `+candidateColumns+`, u.last_name, p.bio, p.last_seen_at,
			ARRAY(SELECT gender FROM profile_seeks WHERE user_id = u.id ORDER BY gender),
			ARRAY(SELECT id::text FROM photos WHERE user_id = u.id ORDER BY position, id),
			`+relationColumns+`
		FROM users u JOIN profiles p ON p.user_id = u.id LEFT JOIN places pl ON pl.id = p.place_id
		WHERE u.username = $2 AND u.id <> $1 AND `+known,
		viewerID, username).Scan(append(fields, relationFields(&p.Relation)...)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, domain.ErrNoPerson
	}
	return p, err
}

// lockPair makes actions between two people wait for each other. The fixed
// order keeps two of them from waiting in a circle.
func lockPair(ctx context.Context, tx pgx.Tx, a, b string) error {
	_, err := tx.Exec(ctx, `SELECT FROM profiles WHERE user_id IN ($1, $2) ORDER BY user_id FOR NO KEY UPDATE`, a, b)
	return err
}

// between locks two people and returns the other's id and the relation.
func between(ctx context.Context, tx pgx.Tx, actorID, username string) (string, domain.Relation, error) {
	var r domain.Relation
	var otherID string
	err := tx.QueryRow(ctx, `SELECT u.id::text FROM users u JOIN profiles p ON p.user_id = u.id
		WHERE u.username = $2 AND u.id <> $1 AND `+known, actorID, username).Scan(&otherID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", r, domain.ErrNoPerson
	}
	if err != nil {
		return "", r, err
	}
	if err := lockPair(ctx, tx, actorID, otherID); err != nil {
		return "", r, err
	}
	// Read only now: a squish from the other side may have been first.
	err = tx.QueryRow(ctx, `SELECT `+relationColumns+` FROM users u WHERE u.id = $2`, actorID, otherID).
		Scan(relationFields(&r)...)
	return otherID, r, err
}

// Act implements port.People.
func (s People) Act(ctx context.Context, actorID, username string, now time.Time, decide port.Decide) (port.Acted, error) {
	var done port.Acted
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		otherID, relation, err := between(ctx, tx, actorID, username)
		if err != nil {
			return err
		}
		if relation.Match() {
			if relation.Dates, err = datesBetween(ctx, tx, actorID, otherID, now); err != nil {
				return err
			}
		}
		outcome, err := decide(relation)
		if err != nil {
			return err
		}
		done.OtherID = otherID
		if err := apply(ctx, tx, actorID, otherID, now, outcome); err != nil {
			return err
		}
		if outcome.Message != "" {
			if done.Message, err = addMessage(ctx, tx, actorID, otherID, outcome.Message, now); err != nil {
				return err
			}
		}
		if outcome.Date != nil {
			if err := saveDate(ctx, tx, actorID, otherID, *outcome.Date); err != nil {
				return err
			}
		}
		if outcome.Notify != "" {
			done.Notification, err = notify(ctx, tx, otherID, actorID, outcome.Notify, now)
		}
		return err
	})
	return done, err
}

func apply(ctx context.Context, tx pgx.Tx, actorID, otherID string, now time.Time, o domain.Outcome) error {
	pair, timed := []any{actorID, otherID}, []any{actorID, otherID, now}
	for _, step := range []struct {
		wanted bool
		sql    string
		args   []any
	}{
		{o.Visit, `INSERT INTO visits (visitor_id, visited_id, visited_at) VALUES ($1, $2, $3)`, timed},
		{o.FirstVisit, `INSERT INTO visits (visitor_id, visited_id, visited_at) SELECT $1, $2, $3
			WHERE NOT EXISTS (SELECT FROM visits WHERE visitor_id = $1 AND visited_id = $2)`, timed},
		{o.Squish, `INSERT INTO squishes (squisher_id, squished_id, squished_at) VALUES ($1, $2, $3)`, timed},
		{o.Squish, `DELETE FROM mutes WHERE user_id = $1 AND muted_id = $2`, pair},
		{o.Unsquish, `DELETE FROM squishes WHERE squisher_id = $1 AND squished_id = $2`, pair},
		{o.Unsquish, `INSERT INTO mutes (user_id, muted_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, pair},
		{o.Block, `INSERT INTO blocks (blocker_id, blocked_id, blocked_at) VALUES ($1, $2, $3)`, timed},
		{o.Block, `DELETE FROM squishes WHERE (squisher_id, squished_id) IN (($1, $2), ($2, $1))`, pair},
		{o.Block, `DELETE FROM notifications WHERE (user_id, actor_id) IN (($1, $2), ($2, $1))`, pair},
		{o.EndDates, `UPDATE dates SET status = 'cancelled' WHERE (proposer_id, invited_id) IN (($1, $2), ($2, $1))
			AND starts_at > $3 AND status IN ('proposed', 'accepted')`, timed},
		{o.Unblock, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, pair},
		{o.Report, `INSERT INTO reports (reporter_id, reported_id, reported_at) VALUES ($1, $2, $3)`, timed},
	} {
		if !step.wanted {
			continue
		}
		if _, err := tx.Exec(ctx, step.sql, step.args...); err != nil {
			return err
		}
	}
	return nil
}

const notificationColumns = `n.id, n.kind, u.username::text, u.first_name,
	COALESCE((SELECT id::text FROM photos WHERE user_id = u.id ORDER BY position, id LIMIT 1), ''),
	n.created_at, n.read_at IS NOT NULL`

func notificationFields(n *domain.Notification) []any {
	return []any{&n.ID, &n.Kind, &n.Username, &n.FirstName, &n.PhotoID, &n.At, &n.Read}
}

// notify stores news for someone. If the same news is still unread, it only
// moves to the top.
func notify(ctx context.Context, tx pgx.Tx, toID, actorID string, kind domain.NotificationKind, now time.Time) (*domain.Notification, error) {
	var n domain.Notification
	err := tx.QueryRow(ctx, `
		WITH n AS (
			INSERT INTO notifications (user_id, actor_id, kind, created_at) VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id, actor_id, kind) WHERE read_at IS NULL DO UPDATE SET created_at = EXCLUDED.created_at
			RETURNING *)
		SELECT `+notificationColumns+` FROM n JOIN users u ON u.id = n.actor_id`,
		toID, actorID, kind, now).Scan(notificationFields(&n)...)
	return &n, err
}

// encounters holds one query per list, which gives a person and a time for $1.
var encounters = map[domain.EncounterKind]string{
	domain.SquishedMe: `SELECT squisher_id AS id, squished_at AS at FROM squishes WHERE squished_id = $1`,
	domain.ISquished:  `SELECT squished_id AS id, squished_at AS at FROM squishes WHERE squisher_id = $1`,
	domain.VisitedMe:  `SELECT visitor_id AS id, max(visited_at) AS at FROM visits WHERE visited_id = $1 GROUP BY visitor_id`,
	domain.IVisited:   `SELECT visited_id AS id, max(visited_at) AS at FROM visits WHERE visitor_id = $1 GROUP BY visited_id`,
	domain.IBlocked:   `SELECT blocked_id AS id, blocked_at AS at FROM blocks WHERE blocker_id = $1`,
}

// Encounters implements port.People.
func (s People) Encounters(ctx context.Context, viewerID string, kind domain.EncounterKind, limit int) ([]domain.Encounter, error) {
	source, ok := encounters[kind]
	if !ok {
		return nil, domain.NewError(domain.KindNotFound, "There is no such list.")
	}
	rows, err := s.Pool.Query(ctx, `
		SELECT `+candidateColumns+`, e.at
		FROM (`+source+`) e JOIN users u ON u.id = e.id JOIN profiles p ON p.user_id = u.id
			LEFT JOIN places pl ON pl.id = p.place_id
		WHERE $3 OR NOT `+blocked("$1", "u.id")+`
		ORDER BY e.at DESC, u.id LIMIT $2`, viewerID, limit, kind == domain.IBlocked)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Encounter, error) {
		var e domain.Encounter
		return e, row.Scan(append(candidateFields(&e.Candidate), &e.At)...)
	})
}

// SaveLastSeen implements port.People.
func (s People) SaveLastSeen(ctx context.Context, accountID string, at time.Time) error {
	_, err := s.Pool.Exec(ctx, `UPDATE profiles SET last_seen_at = $2 WHERE user_id = $1`, accountID, at)
	return err
}

// Notifications implements port.Notifications.
type Notifications struct{ Pool *pgxpool.Pool }

var _ port.Notifications = Notifications{}

// List implements port.Notifications.
func (s Notifications) List(ctx context.Context, accountID string, limit int) ([]domain.Notification, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+notificationColumns+` FROM notifications n JOIN users u ON u.id = n.actor_id
		WHERE n.user_id = $1 ORDER BY n.created_at DESC, n.id DESC LIMIT $2`, accountID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Notification, error) {
		var n domain.Notification
		return n, row.Scan(notificationFields(&n)...)
	})
}

// MarkRead implements port.Notifications.
func (s Notifications) MarkRead(ctx context.Context, accountID string, ids []int64, now time.Time) error {
	_, err := s.Pool.Exec(ctx, `UPDATE notifications SET read_at = $3
		WHERE user_id = $1 AND id = ANY($2) AND read_at IS NULL`, accountID, ids, now)
	return err
}

// Unread implements port.Notifications.
func (s Notifications) Unread(ctx context.Context, accountID string) (domain.Unread, error) {
	var n domain.Unread
	err := s.Pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL),
		(SELECT count(*) FROM messages WHERE recipient_id = $1 AND read_at IS NULL AND sender_id IN (SELECT id FROM (`+matches+`) m))`,
		accountID).Scan(&n.Notifications, &n.Messages)
	return n, err
}
