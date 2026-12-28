package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// Logins implements port.Logins.
type Logins struct{ Pool *pgxpool.Pool }

var _ port.Logins = Logins{}

// ByIdentity implements port.Logins.
func (s Logins) ByIdentity(ctx context.Context, provider, subject string) (domain.Account, error) {
	return Accounts(s).one(ctx, `SELECT `+accountColumns+` FROM oauth_accounts o JOIN users u ON u.id = o.user_id
		WHERE o.provider = $1 AND o.subject = $2`, provider, subject)
}

func link(ctx context.Context, db execer, accountID, provider, subject string) error {
	_, err := db.Exec(ctx, `INSERT INTO oauth_accounts (provider, subject, user_id) VALUES ($1, $2, $3)`, provider, subject, accountID)
	var conflict *pgconn.PgError
	if errors.As(err, &conflict) && conflict.Code == "23505" { // unique_violation
		return port.ErrIdentityTaken
	}
	return err
}

// Link implements port.Logins.
func (s Logins) Link(ctx context.Context, accountID, provider, subject string) error {
	return link(ctx, s.Pool, accountID, provider, subject)
}

// Unlink implements port.Logins.
func (s Logins) Unlink(ctx context.Context, accountID, provider string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM oauth_accounts WHERE user_id = $1 AND provider = $2`, accountID, provider)
	return err
}

// Linked implements port.Logins.
func (s Logins) Linked(ctx context.Context, accountID string) ([]string, error) {
	rows, err := s.Pool.Query(ctx, `SELECT provider FROM oauth_accounts WHERE user_id = $1`, accountID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// SaveSignup implements port.Logins.
func (s Logins) SaveSignup(ctx context.Context, token port.Secret, who domain.Identity) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO oauth_signups (token_hash, provider, subject, email, first_name, last_name, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, token.Hash, who.Provider, who.Subject, who.Email, who.FirstName, who.LastName, token.Expires)
	return err
}

// Signup implements port.Logins.
func (s Logins) Signup(ctx context.Context, hash []byte, now time.Time) (domain.Identity, error) {
	who := domain.Identity{EmailVerified: true}
	err := s.Pool.QueryRow(ctx, `SELECT provider, subject, email::text, first_name, last_name FROM oauth_signups
		WHERE token_hash = $1 AND expires_at > $2`, hash, now).Scan(&who.Provider, &who.Subject, &who.Email, &who.FirstName, &who.LastName)
	if errors.Is(err, pgx.ErrNoRows) {
		return who, errNoAccount
	}
	return who, err
}

// CompleteSignup implements port.Logins.
func (s Logins) CompleteSignup(ctx context.Context, hash []byte, a domain.Account, now time.Time) (string, error) {
	var id string
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var provider, subject string
		err := tx.QueryRow(ctx, `DELETE FROM oauth_signups WHERE token_hash = $1 AND expires_at > $2 RETURNING provider, subject`,
			hash, now).Scan(&provider, &subject)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNoAccount
		}
		if err != nil {
			return err
		}
		if id, err = insertAccount(ctx, tx, a); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET confirmed_at = $2 WHERE id = $1`, id, now); err != nil {
			return err
		}
		return link(ctx, tx, id, provider, subject)
	})
	return id, taken(err)
}
