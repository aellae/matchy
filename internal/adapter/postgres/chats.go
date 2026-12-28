package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// Chats implements port.Chats.
type Chats struct{ Pool *pgxpool.Pool }

var _ port.Chats = Chats{}

func addMessage(ctx context.Context, tx pgx.Tx, fromID, toID, text string, now time.Time) (*domain.Message, error) {
	m := domain.Message{Mine: true, Text: text, At: now}
	err := tx.QueryRow(ctx, `INSERT INTO messages (sender_id, recipient_id, body, sent_at) VALUES ($1, $2, $3, $4) RETURNING id`,
		fromID, toID, text, now).Scan(&m.ID)
	return &m, err
}

// matches gives the other person of every match of $1, and when it began.
// Squishes can't outlive a block, so there is nothing else to check.
const matches = `SELECT mine.squished_id AS id, greatest(mine.squished_at, theirs.squished_at) AS since
	FROM squishes mine JOIN squishes theirs ON theirs.squisher_id = mine.squished_id AND theirs.squished_id = mine.squisher_id
	WHERE mine.squisher_id = $1`

// List implements port.Chats.
func (s Chats) List(ctx context.Context, accountID string) ([]domain.Chat, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT u.id::text, u.username::text, u.first_name,
			COALESCE((SELECT id::text FROM photos WHERE user_id = u.id ORDER BY position, id LIMIT 1), ''), m.since,
			(SELECT count(*) FROM messages WHERE recipient_id = $1 AND sender_id = u.id AND read_at IS NULL),
			last.id, last.sender_id = $1, last.body, last.sent_at
		FROM (`+matches+`) m JOIN users u ON u.id = m.id
			LEFT JOIN LATERAL (SELECT * FROM messages
				WHERE least(sender_id, recipient_id) = least($1, u.id) AND greatest(sender_id, recipient_id) = greatest($1, u.id)
				ORDER BY id DESC LIMIT 1) last ON true
		ORDER BY greatest(last.sent_at, m.since) DESC, u.id`, accountID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Chat, error) {
		var c domain.Chat
		var id *int64
		var mine *bool
		var text *string
		var at *time.Time
		err := row.Scan(&c.ID, &c.Username, &c.FirstName, &c.PhotoID, &c.Since, &c.Unread, &id, &mine, &text, &at)
		if id != nil {
			c.Last = &domain.Message{ID: *id, Mine: *mine, Text: *text, At: *at}
		}
		return c, err
	})
}

// Messages implements port.Chats.
func (s Chats) Messages(ctx context.Context, accountID, otherID string, before int64, limit int) ([]domain.Message, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT id, sender_id = $1, body, sent_at FROM messages
		WHERE least(sender_id, recipient_id) = least($1::uuid, $2::uuid) AND greatest(sender_id, recipient_id) = greatest($1::uuid, $2::uuid)
			AND ($3::bigint = 0 OR id < $3)
		ORDER BY id DESC LIMIT $4`, accountID, otherID, before, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Message, error) {
		var m domain.Message
		return m, row.Scan(&m.ID, &m.Mine, &m.Text, &m.At)
	})
}

// MarkRead implements port.Chats.
func (s Chats) MarkRead(ctx context.Context, accountID, otherID string, upTo int64, now time.Time) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE messages SET read_at = $4
			WHERE recipient_id = $1 AND sender_id = $2 AND id <= $3 AND read_at IS NULL`, accountID, otherID, upTo, now); err != nil {
			return err
		}
		// Whoever read everything doesn't need the notification either.
		_, err := tx.Exec(ctx, `UPDATE notifications SET read_at = $3
			WHERE user_id = $1 AND actor_id = $2 AND kind = 'message' AND read_at IS NULL
				AND NOT EXISTS (SELECT FROM messages WHERE recipient_id = $1 AND sender_id = $2 AND read_at IS NULL)`,
			accountID, otherID, now)
		return err
	})
}
