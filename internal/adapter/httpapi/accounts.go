package httpapi

import (
	"net/http"
	"strings"
	"time"

	"matchy/internal/domain"
	"matchy/internal/platform/ratelimit"
)

// limits slows down guessing and mass emails.
type limits struct {
	signInName, signInIP, register, emailAddress, emailIP, links, newEmail, uploads, actions, messages, typing, signals *ratelimit.Limiter
}

func newLimits(now func() time.Time, scale int) limits {
	limit := func(n int, per time.Duration) *ratelimit.Limiter { return ratelimit.New(n*scale, per, now) }
	return limits{
		// Per username and address together, so that nobody can lock out
		// someone else by guessing wrongly on purpose.
		signInName:   limit(10, 15*time.Minute),
		signInIP:     limit(100, 15*time.Minute),
		register:     limit(40, time.Hour),
		emailAddress: limit(5, time.Hour),
		emailIP:      limit(40, time.Hour),
		links:        limit(60, 15*time.Minute),
		newEmail:     limit(10, time.Hour),
		// Enough for a very curious evening.
		actions:  limit(600, time.Hour),
		messages: limit(60, time.Minute),
		typing:   limit(60, time.Minute),
		signals:  limit(60, time.Minute),
		uploads:  limit(60, time.Hour),
	}
}

func allow(l *ratelimit.Limiter, key string) error {
	if l.Allow(key) {
		return nil
	}
	return domain.NewError(domain.KindRateLimited, "Too many attempts. Take a break and try again later.")
}

func (s *server) register(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Username, Email, FirstName, LastName, BirthDate, Password string }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := allow(s.limits.register, clientIP(r)); err != nil {
		return err
	}
	if err := s.accounts.Register(r.Context(), domain.Registration(in), language(r)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

func (s *server) signIn(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Username, Password string }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	ip := clientIP(r)
	key := ip + " " + strings.ToLower(strings.TrimSpace(in.Username))
	if err := allow(s.limits.signInIP, ip); err != nil {
		return err
	}
	if err := allow(s.limits.signInName, key); err != nil {
		return err
	}
	account, token, err := s.accounts.SignIn(r.Context(), in.Username, in.Password)
	if err != nil {
		return err
	}
	s.limits.signInName.Forget(key)
	s.setSession(w, token)
	writeJSON(s.log, w, http.StatusOK, newSessionBody(account, token))
	return nil
}

func (s *server) signOut(w http.ResponseWriter, r *http.Request) error {
	if token := s.sessionToken(r); token != "" {
		if err := s.accounts.SignOut(r.Context(), token); err != nil {
			return err
		}
	}
	s.setSession(w, "")
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *server) confirm(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Token string }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := allow(s.limits.links, clientIP(r)); err != nil {
		return err
	}
	if err := s.accounts.Confirm(r.Context(), in.Token); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *server) resetPassword(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Token, Password string }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := allow(s.limits.links, clientIP(r)); err != nil {
		return err
	}
	if err := s.accounts.ResetPassword(r.Context(), in.Token, in.Password); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *server) resendConfirmation(w http.ResponseWriter, r *http.Request) error {
	email, err := s.emailRequest(w, r)
	if err != nil {
		return err
	}
	if err := s.accounts.ResendConfirmation(r.Context(), email, language(r)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

func (s *server) forgotPassword(w http.ResponseWriter, r *http.Request) error {
	email, err := s.emailRequest(w, r)
	if err != nil {
		return err
	}
	if err := s.accounts.ForgotPassword(r.Context(), email, language(r)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

// emailRequest reads a form that leads to an email. The limit counts whether or
// not the address has an account, so it reveals nothing either.
func (s *server) emailRequest(w http.ResponseWriter, r *http.Request) (string, error) {
	var in struct{ Email string }
	if err := readJSON(w, r, &in); err != nil {
		return "", err
	}
	if err := allow(s.limits.emailIP, clientIP(r)); err != nil {
		return "", err
	}
	return in.Email, allow(s.limits.emailAddress, strings.ToLower(strings.TrimSpace(in.Email)))
}
