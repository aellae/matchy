// Package usecase holds what people can do in Matchy.
package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"strings"
	"time"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// How long things stay valid.
const (
	SessionLife     = 30 * 24 * time.Hour
	confirmLife     = 24 * time.Hour
	resetLife       = time.Hour
	unconfirmedLife = 7 * 24 * time.Hour
)

// CodeUnconfirmed lets the client offer a new confirmation email.
const CodeUnconfirmed = "unconfirmed"

// Accounts covers registration, signing in and out, and passwords.
type Accounts struct {
	Store     port.Accounts
	Mail      port.Mailer
	Live      port.Live
	Passwords port.Passwords
	// Common reports whether a word is too common for a password.
	Common func(string) bool
	Now    func() time.Time
}

// newSecret returns a random token for the user and the part that is stored.
// Someone who reads the database can't use what they find there.
func (a *Accounts) newSecret(life time.Duration) (string, port.Secret) {
	token := rand.Text()
	return token, port.Secret{Hash: hashToken(token), Expires: a.Now().Add(life)}
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// Register creates an account and emails a confirmation link. If the email
// already has an account, the answer is the same and its owner gets an email
// instead: strangers must not learn who uses a dating site.
func (a *Accounts) Register(ctx context.Context, form domain.Registration, language domain.Language) error {
	account, err := form.Check(a.Now(), a.Common)
	if err != nil {
		return err
	}
	account.PasswordHash = a.Passwords.Hash(form.Password)
	token, link := a.newSecret(confirmLife)

	switch err := a.Store.Create(ctx, account, link); {
	case errors.Is(err, port.ErrUsernameTaken):
		return usernameTaken()
	case errors.Is(err, port.ErrEmailTaken):
		owner, err := a.Store.ByEmail(ctx, account.Email)
		if err != nil {
			return err
		}
		a.Mail.AlreadyRegistered(language, owner)
		return nil
	case err != nil:
		return err
	}
	a.Mail.Confirm(language, account, token)
	return nil
}

func usernameTaken() error {
	return &domain.Error{Kind: domain.KindConflict, Message: "This username is taken.",
		Fields: map[string]string{"username": "This username is taken. Try another one."}}
}

// ResendConfirmation emails a new link. It never reveals whether it did.
func (a *Accounts) ResendConfirmation(ctx context.Context, email string, language domain.Language) error {
	account, found, err := a.find(ctx, email)
	if err != nil || !found || account.Confirmed {
		return err
	}
	token, link := a.newSecret(confirmLife)
	if err := a.Store.ReplaceLink(ctx, account.ID, port.PurposeConfirm, link); err != nil {
		return err
	}
	a.Mail.Confirm(language, account, token)
	return nil
}

func (a *Accounts) find(ctx context.Context, email string) (domain.Account, bool, error) {
	email = strings.TrimSpace(email)
	if !domain.ValidEmail(email) {
		p := domain.Problems{}
		p.Add("email", "This doesn't look like an email address.")
		return domain.Account{}, false, p.Err()
	}
	account, err := a.Store.ByEmail(ctx, email)
	if domain.IsKind(err, domain.KindNotFound) {
		return domain.Account{}, false, nil
	}
	return account, err == nil, err
}

func badLink(err error) error {
	if domain.IsKind(err, domain.KindNotFound) {
		return domain.NewError(domain.KindNotFound, "This link has expired or was already used. Ask for a new one.")
	}
	return err
}

// Confirm proves an email address with the token from the link.
func (a *Accounts) Confirm(ctx context.Context, token string) error {
	return badLink(a.Store.Confirm(ctx, hashToken(token), a.Now()))
}

// SignIn checks a username and password and returns a session token.
func (a *Accounts) SignIn(ctx context.Context, username, password string) (domain.Account, string, error) {
	var account domain.Account
	// A name that can't exist isn't looked up: PostgreSQL answers some
	// characters with an error.
	if username = strings.TrimSpace(username); domain.ValidUsername(username) {
		var err error
		account, err = a.Store.ByUsername(ctx, username)
		if err != nil && !domain.IsKind(err, domain.KindNotFound) {
			return domain.Account{}, "", err
		}
	}
	// For an unknown name the hash is empty, which takes just as long.
	if !a.Passwords.Matches(password, account.PasswordHash) {
		return domain.Account{}, "", domain.NewError(domain.KindUnauthenticated, "The username or the password is not right.")
	}
	if !account.Confirmed {
		// Only shown with the right password, so it tells strangers nothing.
		return domain.Account{}, "", &domain.Error{Kind: domain.KindForbidden, Code: CodeUnconfirmed,
			Message: "Confirm your email address first, with the link we sent you."}
	}
	token, session := a.newSecret(SessionLife)
	if err := a.Store.AddSession(ctx, account.ID, session); err != nil {
		return domain.Account{}, "", err
	}
	return account, token, nil
}

// Session returns the account behind a session token.
func (a *Accounts) Session(ctx context.Context, token string) (domain.Account, error) {
	return a.Store.BySession(ctx, hashToken(token), a.Now())
}

// SessionHash is how a session is known where its token must not be.
func (a *Accounts) SessionHash(token string) []byte { return hashToken(token) }

// SignOut ends a session. Ending one that is already gone is fine.
func (a *Accounts) SignOut(ctx context.Context, token string) error {
	hash := hashToken(token)
	if err := a.Store.RemoveSession(ctx, hash); err != nil {
		return err
	}
	a.Live.EndSession(hash)
	return nil
}

// ForgotPassword emails a reset link. It never reveals whether it did.
func (a *Accounts) ForgotPassword(ctx context.Context, email string, language domain.Language) error {
	account, found, err := a.find(ctx, email)
	if err != nil || !found {
		return err
	}
	token, link := a.newSecret(resetLife)
	if err := a.Store.ReplaceLink(ctx, account.ID, port.PurposeReset, link); err != nil {
		return err
	}
	a.Mail.ResetPassword(language, account, token)
	return nil
}

// ResetPassword changes the password with the token from the link and ends
// every session. A refused password doesn't use up the link.
func (a *Accounts) ResetPassword(ctx context.Context, token, password string) error {
	hash := hashToken(token)
	account, err := a.Store.ByLink(ctx, port.PurposeReset, hash, a.Now())
	if err != nil {
		return badLink(err)
	}
	if problem := domain.PasswordProblem(password, account, a.Common); problem != "" {
		p := domain.Problems{}
		p.Add("password", problem)
		return p.Err()
	}
	if err := a.Store.ResetPassword(ctx, hash, a.Passwords.Hash(password), a.Now()); err != nil {
		return badLink(err)
	}
	a.Live.EndAccount(account.ID)
	return nil
}

// CleanUp removes what has expired. Unconfirmed accounts go after a week, so
// that a mistyped email doesn't keep a username forever.
func (a *Accounts) CleanUp(ctx context.Context) error {
	return a.Store.RemoveExpired(ctx, a.Now(), a.Now().Add(-unconfirmedLife))
}

// Rename changes the first and last name.
func (a *Accounts) Rename(ctx context.Context, accountID, first, last string) error {
	first, last, err := domain.CheckNames(first, last)
	if err != nil {
		return err
	}
	return a.Store.Rename(ctx, accountID, first, last)
}

// AskNewEmail sends a link to a new address, which counts only once the link is
// used. It needs the password: whoever controls the address can take over the
// account. As in Register, a taken address isn't revealed.
func (a *Accounts) AskNewEmail(ctx context.Context, account domain.Account, email, password string, language domain.Language) error {
	email = strings.TrimSpace(email)
	p := domain.Problems{}
	if !domain.ValidEmail(email) {
		p.Add("email", "This doesn't look like an email address.")
	} else if strings.EqualFold(email, account.Email) {
		p.Add("email", "This is already your address.")
	}
	if !a.Passwords.Matches(password, account.PasswordHash) {
		p.Add("password", "This is not your password.")
	}
	if err := p.Err(); err != nil {
		return err
	}
	owner, err := a.Store.ByEmail(ctx, email)
	if err == nil && owner.Confirmed {
		a.Mail.AlreadyRegistered(language, owner)
		return nil
	}
	if err != nil && !domain.IsKind(err, domain.KindNotFound) {
		return err
	}
	token, link := a.newSecret(confirmLife)
	if err := a.Store.AskNewEmail(ctx, account.ID, email, link); err != nil {
		return err
	}
	account.Email = email
	a.Mail.ConfirmNewEmail(language, account, token)
	return nil
}

// ChangeEmail completes the change and tells the old address about it.
func (a *Accounts) ChangeEmail(ctx context.Context, token string, language domain.Language) error {
	before, err := a.Store.ChangeEmail(ctx, hashToken(token), a.Now())
	if errors.Is(err, port.ErrEmailTaken) {
		return domain.NewError(domain.KindConflict, "This address belongs to another account by now.")
	}
	if err != nil {
		return badLink(err)
	}
	a.Mail.EmailChanged(language, before)
	return nil
}
