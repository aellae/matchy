package port

import (
	"context"
	"errors"
	"time"

	"matchy/internal/domain"
)

// ErrIdentityTaken means that the outside account already opens another one.
var ErrIdentityTaken = errors.New("identity taken")

// Logins stores which outside accounts open which of ours.
type Logins interface {
	// ByIdentity returns the account or a domain error of kind not found.
	ByIdentity(ctx context.Context, provider, subject string) (domain.Account, error)
	Link(ctx context.Context, accountID, provider, subject string) error
	Unlink(ctx context.Context, accountID, provider string) error
	Linked(ctx context.Context, accountID string) ([]string, error)

	// SaveSignup keeps an identity until its owner has chosen a username.
	SaveSignup(ctx context.Context, token Secret, identity domain.Identity) error
	Signup(ctx context.Context, tokenHash []byte, now time.Time) (domain.Identity, error)
	// CompleteSignup uses up the token and creates a confirmed, linked account.
	CompleteSignup(ctx context.Context, tokenHash []byte, account domain.Account, now time.Time) (string, error)
}

// Provider is a site people can sign in with.
type Provider struct{ ID, Name string }

// OAuth talks to those sites.
type OAuth interface {
	Providers() []Provider
	// Address is where the person agrees. ok is false for an unknown provider.
	Address(provider, state, verifier string) (address string, ok bool)
	// Identify exchanges the code that came back for who it belongs to.
	Identify(ctx context.Context, provider, code, verifier string) (domain.Identity, error)
}
