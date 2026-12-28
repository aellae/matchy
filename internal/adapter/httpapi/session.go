package httpapi

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"

	"matchy/internal/domain"
	"matchy/internal/usecase"
)

const csrfHeader = "X-CSRF-Token"

// cookieName uses the __Host- prefix on HTTPS: browsers then refuse a cookie
// planted by another subdomain. The prefix isn't allowed without HTTPS.
func (s *server) cookieName() string {
	if s.https {
		return "__Host-matchy_session"
	}
	return "matchy_session"
}

func (s *server) setSession(w http.ResponseWriter, token string) {
	c := http.Cookie{Name: s.cookieName(), Value: token, Path: "/", HttpOnly: true, Secure: s.https,
		SameSite: http.SameSiteLaxMode, MaxAge: int(usecase.SessionLife.Seconds())}
	if token == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, &c)
}

func (s *server) sessionToken(r *http.Request) string {
	c, err := r.Cookie(s.cookieName())
	if err != nil {
		return ""
	}
	return c.Value
}

// csrfToken is derived from the session token, so there is nothing to store. It
// can't be turned back into the session token.
func csrfToken(session string) string {
	sum := sha256.Sum256([]byte("csrf:" + session))
	return hex.EncodeToString(sum[:])
}

// protect refuses changes that don't come from our own pages. Browsers always
// say where a request comes from, and only our pages can read the CSRF token.
// Without a session there is no token yet, and the origin is what counts.
func (s *server) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		if r.Header.Get("Origin") != s.baseURL {
			s.fail(w, r, &domain.Error{Kind: domain.KindForbidden, Code: "wrong_origin",
				Message: fmt.Sprintf("Open Matchy at %s and try again.", s.baseURL)})
			return
		}
		if token := s.sessionToken(r); token != "" &&
			subtle.ConstantTimeCompare([]byte(r.Header.Get(csrfHeader)), []byte(csrfToken(token))) != 1 {
			s.fail(w, r, &domain.Error{Kind: domain.KindForbidden, Code: "stale_session",
				Message: "Your session has changed. Please try again."})
			return
		}
		next.ServeHTTP(w, r)
	})
}

type sessionUser struct {
	Username  string `json:"username"`
	FirstName string `json:"firstName"`
}

type sessionBody struct {
	User      *sessionUser `json:"user"`
	CSRFToken string       `json:"csrfToken"`
}

func newSessionBody(a domain.Account, token string) sessionBody {
	return sessionBody{&sessionUser{a.Username, a.FirstName}, csrfToken(token)}
}

// session says who is signed in. Nobody is a normal answer and not a 401,
// which browsers would print as an error on every public page.
func (s *server) session(w http.ResponseWriter, r *http.Request) error {
	token := s.sessionToken(r)
	if token == "" {
		writeJSON(s.log, w, http.StatusOK, sessionBody{})
		return nil
	}
	account, err := s.accounts.Session(r.Context(), token)
	if domain.IsKind(err, domain.KindNotFound) {
		// Drop the old cookie, or it would block the next sign-in.
		s.setSession(w, "")
		writeJSON(s.log, w, http.StatusOK, sessionBody{})
		return nil
	}
	if err != nil {
		return err
	}
	writeJSON(s.log, w, http.StatusOK, newSessionBody(account, token))
	return nil
}

// clientIP is the address of the connection. Headers such as X-Forwarded-For
// are ignored, because anyone can write them.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
