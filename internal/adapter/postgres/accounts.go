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

// Accounts implements port.Accounts.
type Accounts struct{ Pool *pgxpool.Pool }

var _ port.Accounts = Accounts{}

const accountColumns = `u.id::text, u.username::text, u.email::text, u.first_name, u.last_name,
	u.birth_date, u.password_hash, u.confirmed_at IS NOT NULL`

func (s Accounts) one(ctx context.Context, query string, args ...any) (domain.Account, error) {
	var a domain.Account
	err := s.Pool.QueryRow(ctx, query, args...).Scan(&a.ID, &a.Username, &a.Email, &a.FirstName, &a.LastName,
		&a.BirthDate, &a.PasswordHash, &a.Confirmed)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, errNoAccount
	}
	return a, err
}

var errNoAccount = domain.NewError(domain.KindNotFound, "This account does not exist.")

// Create implements port.Accounts.
func (s Accounts) Create(ctx context.Context, a domain.Account, confirm port.Secret) error {
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		id, err := insertAccount(ctx, tx, a)
		if err != nil {
			return err
		}
		return replaceLink(ctx, tx, id, port.PurposeConfirm, confirm)
	})
	return taken(err)
}

// insertAccount adds an account with an empty profile. It replaces one with the
// same email that nobody confirmed.
func insertAccount(ctx context.Context, tx pgx.Tx, a domain.Account) (string, error) {
	if _, err := tx.Exec(ctx, `DELETE FROM users WHERE email = $1 AND confirmed_at IS NULL`, a.Email); err != nil {
		return "", err
	}
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO users (username, email, first_name, last_name, birth_date, password_hash)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id::text`,
		a.Username, a.Email, a.FirstName, a.LastName, a.BirthDate, a.PasswordHash).Scan(&id)
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `INSERT INTO profiles (user_id) VALUES ($1)`, id)
	return id, err
}

// taken recognises the errors of a username or email that is already in use.
func taken(err error) error {
	var conflict *pgconn.PgError
	if errors.As(err, &conflict) {
		switch conflict.ConstraintName {
		case "users_username_key":
			return port.ErrUsernameTaken
		case "users_email_key":
			return port.ErrEmailTaken
		}
	}
	return err
}

// ByUsername implements port.Accounts.
func (s Accounts) ByUsername(ctx context.Context, username string) (domain.Account, error) {
	return s.one(ctx, `SELECT `+accountColumns+` FROM users u WHERE u.username = $1`, username)
}

// ByEmail implements port.Accounts.
func (s Accounts) ByEmail(ctx context.Context, email string) (domain.Account, error) {
	return s.one(ctx, `SELECT `+accountColumns+` FROM users u WHERE u.email = $1`, email)
}

// BySession implements port.Accounts.
func (s Accounts) BySession(ctx context.Context, hash []byte, now time.Time) (domain.Account, error) {
	return s.one(ctx, `SELECT `+accountColumns+` FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > $2`, hash, now)
}

// ByLink implements port.Accounts.
func (s Accounts) ByLink(ctx context.Context, purpose port.Purpose, hash []byte, now time.Time) (domain.Account, error) {
	return s.one(ctx, `SELECT `+accountColumns+` FROM email_tokens t JOIN users u ON u.id = t.user_id
		WHERE t.token_hash = $1 AND t.purpose = $2 AND t.expires_at > $3`, hash, purpose, now)
}

// AddSession implements port.Accounts.
func (s Accounts) AddSession(ctx context.Context, accountID string, session port.Secret) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		session.Hash, accountID, session.Expires)
	return err
}

// RemoveSession implements port.Accounts.
func (s Accounts) RemoveSession(ctx context.Context, hash []byte) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, hash)
	return err
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func replaceLink(ctx context.Context, db execer, accountID string, purpose port.Purpose, link port.Secret) error {
	_, err := db.Exec(ctx, `
		INSERT INTO email_tokens (token_hash, user_id, purpose, expires_at) VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, purpose) DO UPDATE SET token_hash = EXCLUDED.token_hash, expires_at = EXCLUDED.expires_at`,
		link.Hash, accountID, purpose, link.Expires)
	return err
}

// ReplaceLink implements port.Accounts.
func (s Accounts) ReplaceLink(ctx context.Context, accountID string, purpose port.Purpose, link port.Secret) error {
	return replaceLink(ctx, s.Pool, accountID, purpose, link)
}

// useLink deletes a valid link and returns its account. Deleting and reading in
// one statement means that two requests can't both use it.
func useLink(ctx context.Context, tx pgx.Tx, purpose port.Purpose, hash []byte, now time.Time) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `DELETE FROM email_tokens WHERE token_hash = $1 AND purpose = $2 AND expires_at > $3
		RETURNING user_id::text`, hash, purpose, now).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errNoAccount
	}
	return id, err
}

// Confirm implements port.Accounts.
func (s Accounts) Confirm(ctx context.Context, hash []byte, now time.Time) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		id, err := useLink(ctx, tx, port.PurposeConfirm, hash, now)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE users SET confirmed_at = COALESCE(confirmed_at, $2) WHERE id = $1`, id, now)
		return err
	})
}

// ResetPassword implements port.Accounts.
func (s Accounts) ResetPassword(ctx context.Context, hash []byte, passwordHash string, now time.Time) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		id, err := useLink(ctx, tx, port.PurposeReset, hash, now)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, confirmed_at = COALESCE(confirmed_at, $3)
			WHERE id = $1`, id, passwordHash, now); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, id)
		return err
	})
}

// RemoveExpired implements port.Accounts.
func (s Accounts) RemoveExpired(ctx context.Context, now, unconfirmedSince time.Time) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= $1`, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM email_tokens WHERE expires_at <= $1`, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM oauth_signups WHERE expires_at <= $1`, now); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM users WHERE confirmed_at IS NULL AND created_at < $1`, unconfirmedSince)
		return err
	})
}

// Rename implements port.Accounts.
func (s Accounts) Rename(ctx context.Context, accountID, firstName, lastName string) error {
	_, err := s.Pool.Exec(ctx, `UPDATE users SET first_name = $2, last_name = $3 WHERE id = $1`, accountID, firstName, lastName)
	return err
}

// AskNewEmail implements port.Accounts.
func (s Accounts) AskNewEmail(ctx context.Context, accountID, email string, link port.Secret) error {
	_, err := s.Pool.Exec(ctx, `
		INSERT INTO email_tokens (token_hash, user_id, purpose, expires_at, new_email) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, purpose) DO UPDATE SET token_hash = EXCLUDED.token_hash,
			expires_at = EXCLUDED.expires_at, new_email = EXCLUDED.new_email`,
		link.Hash, accountID, port.PurposeChangeEmail, link.Expires, email)
	return err
}

// ChangeEmail implements port.Accounts.
func (s Accounts) ChangeEmail(ctx context.Context, hash []byte, now time.Time) (domain.Account, error) {
	before, err := s.ByLink(ctx, port.PurposeChangeEmail, hash, now)
	if err != nil {
		return before, err
	}
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var id, email string
		err := tx.QueryRow(ctx, `DELETE FROM email_tokens WHERE token_hash = $1 AND purpose = $2 AND expires_at > $3
			RETURNING user_id::text, new_email::text`, hash, port.PurposeChangeEmail, now).Scan(&id, &email)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNoAccount
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM users WHERE email = $1 AND confirmed_at IS NULL`, email); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET email = $2 WHERE id = $1`, id, email); err != nil {
			return err
		}
		// A reset link in the old mailbox must stop working too.
		_, err = tx.Exec(ctx, `DELETE FROM email_tokens WHERE user_id = $1`, id)
		return err
	})
	return before, taken(err)
}
