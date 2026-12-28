// Package port holds the interfaces that the use cases need from outside.
package port

import (
	"context"
	"errors"
	"time"

	"matchy/internal/domain"
)

// A registration can fail on these two. The caller decides what to reveal.
var (
	ErrUsernameTaken = errors.New("username taken")
	ErrEmailTaken    = errors.New("email taken")
)

// Purpose says what an emailed link is for.
type Purpose string

// The purposes of an emailed link.
const (
	PurposeConfirm     Purpose = "confirm"
	PurposeReset       Purpose = "reset"
	PurposeChangeEmail Purpose = "change-email"
)

// Secret is the stored side of a random token: only its hash and end date.
type Secret struct {
	Hash    []byte
	Expires time.Time
}

// Accounts stores accounts, sessions and emailed links. Lookups that find
// nothing return a domain error of kind not found.
type Accounts interface {
	// Create adds an unconfirmed account with its confirmation link. It
	// replaces an unconfirmed account with the same email.
	Create(ctx context.Context, account domain.Account, confirm Secret) error
	ByUsername(ctx context.Context, username string) (domain.Account, error)
	ByEmail(ctx context.Context, email string) (domain.Account, error)
	BySession(ctx context.Context, hash []byte, now time.Time) (domain.Account, error)
	ByLink(ctx context.Context, purpose Purpose, hash []byte, now time.Time) (domain.Account, error)

	AddSession(ctx context.Context, accountID string, session Secret) error
	RemoveSession(ctx context.Context, hash []byte) error

	// ReplaceLink stores a link and ends earlier ones with the same purpose.
	ReplaceLink(ctx context.Context, accountID string, purpose Purpose, link Secret) error
	// Confirm uses up a confirmation link.
	Confirm(ctx context.Context, hash []byte, now time.Time) error
	// ResetPassword uses up a reset link, changes the password and ends every
	// session. The link proved the email address, so it confirms that too.
	ResetPassword(ctx context.Context, hash []byte, passwordHash string, now time.Time) error

	Rename(ctx context.Context, accountID, firstName, lastName string) error
	// AskNewEmail stores a new address with the link that will confirm it.
	AskNewEmail(ctx context.Context, accountID, email string, link Secret) error
	// ChangeEmail uses up such a link and returns the account as it was before.
	// It returns ErrEmailTaken if someone else got the address first.
	ChangeEmail(ctx context.Context, hash []byte, now time.Time) (domain.Account, error)

	// RemoveExpired deletes old sessions and links, and accounts that nobody
	// confirmed since the given time.
	RemoveExpired(ctx context.Context, now, unconfirmedSince time.Time) error
}

// Mailer sends the account emails. It returns at once and delivers in the
// background, so that the time taken reveals nothing. The language is that of
// whoever asked, who is nearly always the reader.
type Mailer interface {
	Confirm(language domain.Language, to domain.Account, token string)
	AlreadyRegistered(language domain.Language, to domain.Account)
	ResetPassword(language domain.Language, to domain.Account, token string)
	// ConfirmNewEmail goes to the new address in to.Email.
	ConfirmNewEmail(language domain.Language, to domain.Account, token string)
	// EmailChanged goes to the old address in to.Email.
	EmailChanged(language domain.Language, to domain.Account)
}

// Passwords hashes passwords.
type Passwords interface {
	Hash(password string) string
	// Matches does the same work for an empty hash, then says no.
	Matches(password, hash string) bool
}
