package usecase

import (
	"context"
	"errors"
	"slices"
	"time"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// signupLife is how long someone has to choose a username.
const signupLife = 30 * time.Minute

// Logins covers signing in with an account at another site.
type Logins struct {
	Store    port.Logins
	OAuth    port.OAuth
	Accounts *Accounts
}

// Arrival says how somebody came back from the other site. One of the two
// tokens is set.
type Arrival struct {
	// Session signs in someone we know.
	Session string
	// Signup lets someone new choose a username.
	Signup string
}

// Arrive signs in the owner of an identity, or starts a new account. An email
// that belongs to one of our accounts is no proof of owning that account.
func (l *Logins) Arrive(ctx context.Context, provider, code, verifier string) (Arrival, error) {
	who, err := l.OAuth.Identify(ctx, provider, code, verifier)
	if err != nil {
		return Arrival{}, err
	}
	account, err := l.Store.ByIdentity(ctx, who.Provider, who.Subject)
	if err == nil {
		token, session := l.Accounts.newSecret(SessionLife)
		return Arrival{Session: token}, l.Accounts.Store.AddSession(ctx, account.ID, session)
	}
	if !domain.IsKind(err, domain.KindNotFound) {
		return Arrival{}, err
	}
	if !who.EmailVerified || !domain.ValidEmail(who.Email) {
		return Arrival{}, &domain.Error{Kind: domain.KindForbidden, Code: "unverified", Message: "This account has no confirmed email address."}
	}
	owner, err := l.Accounts.Store.ByEmail(ctx, who.Email)
	if err == nil && owner.Confirmed {
		// Safe to say: the other site has just proved whose address this is.
		return Arrival{}, &domain.Error{Kind: domain.KindConflict, Code: "known_email", Message: "This email address already has an account."}
	}
	if err != nil && !domain.IsKind(err, domain.KindNotFound) {
		return Arrival{}, err
	}
	who.FirstName, who.LastName = domain.TidyName(who.FirstName), domain.TidyName(who.LastName)
	token, signup := l.Accounts.newSecret(signupLife)
	return Arrival{Signup: token}, l.Store.SaveSignup(ctx, signup, who)
}

// Link lets an identity open the account of someone who is signed in.
func (l *Logins) Link(ctx context.Context, accountID, provider, code, verifier string) error {
	who, err := l.OAuth.Identify(ctx, provider, code, verifier)
	if err != nil {
		return err
	}
	err = l.Store.Link(ctx, accountID, who.Provider, who.Subject)
	if errors.Is(err, port.ErrIdentityTaken) {
		return &domain.Error{Kind: domain.KindConflict, Code: "taken", Message: "This is already connected to an account."}
	}
	return err
}

// Unlink ends that. The last way into an account can't be removed.
func (l *Logins) Unlink(ctx context.Context, account domain.Account, provider string) error {
	linked, err := l.Store.Linked(ctx, account.ID)
	if err != nil {
		return err
	}
	if account.PasswordHash == "" && len(linked) == 1 && slices.Contains(linked, provider) {
		return domain.NewError(domain.KindConflict, "This is your only way to sign in. Set a password first, with “Forgotten your password?” on the sign-in page.")
	}
	return l.Store.Unlink(ctx, account.ID, provider)
}

// Signup returns what the other site told us, to fill in the form.
func (l *Logins) Signup(ctx context.Context, token string) (domain.Identity, error) {
	who, err := l.Store.Signup(ctx, hashToken(token), l.Accounts.Now())
	return who, badSignup(err)
}

func badSignup(err error) error {
	if domain.IsKind(err, domain.KindNotFound) {
		return domain.NewError(domain.KindNotFound, "This took too long. Please start again from the sign-in page.")
	}
	return err
}

// CompleteSignup creates the account and signs its owner in.
func (l *Logins) CompleteSignup(ctx context.Context, token string, form domain.Registration) (domain.Account, string, error) {
	who, err := l.Signup(ctx, token)
	if err != nil {
		return domain.Account{}, "", err
	}
	form.Email = who.Email
	account, err := form.CheckWithoutPassword(l.Accounts.Now())
	if err != nil {
		return account, "", err
	}
	account.ID, err = l.Store.CompleteSignup(ctx, hashToken(token), account, l.Accounts.Now())
	switch {
	case errors.Is(err, port.ErrUsernameTaken):
		return account, "", usernameTaken()
	case errors.Is(err, port.ErrEmailTaken), errors.Is(err, port.ErrIdentityTaken):
		return account, "", domain.NewError(domain.KindConflict, "You already have an account. Please sign in.")
	case err != nil:
		return account, "", badSignup(err)
	}
	session, secret := l.Accounts.newSecret(SessionLife)
	return account, session, l.Accounts.Store.AddSession(ctx, account.ID, secret)
}
