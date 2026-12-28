package httpapi

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"matchy/internal/domain"
)

const flowCookie = "matchy_oauth"

// setFlow remembers in this browser what it is about to do. Only its owner can
// then finish the flow, and nobody can slip them a code of their own.
func (s *server) setFlow(w http.ResponseWriter, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: flowCookie, Value: value, Path: "/api/oauth/", HttpOnly: true, Secure: s.https,
		SameSite: http.SameSiteLaxMode, MaxAge: age})
}

func (s *server) providers(w http.ResponseWriter, _ *http.Request) error {
	body := []providerBody{}
	for _, p := range s.logins.OAuth.Providers() {
		body = append(body, providerBody{ID: p.ID, Name: p.Name})
	}
	writeJSON(s.log, w, http.StatusOK, body)
	return nil
}

type providerBody struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Linked bool   `json:"linked"`
}

func (s *server) startOAuth(w http.ResponseWriter, r *http.Request) error {
	purpose := "enter"
	if r.URL.Query().Get("link") == "true" {
		purpose = "link"
	}
	state, verifier := rand.Text(), rand.Text()+rand.Text()
	provider := r.PathValue("provider")
	address, ok := s.logins.OAuth.Address(provider, state, verifier)
	if !ok {
		return domain.NewError(domain.KindNotFound, "You can't sign in with this site.")
	}
	s.setFlow(w, strings.Join([]string{provider, purpose, state, verifier}, "."), 600)
	http.Redirect(w, r, address, http.StatusSeeOther)
	return nil
}

// finishOAuth is where the other site sends people back to. It is opened as a
// page, so every result is an address of the client and never JSON.
func (s *server) finishOAuth(w http.ResponseWriter, r *http.Request) error {
	back := func(to string) error {
		// The address of this request holds the code. It must not be passed on.
		w.Header().Set("Referrer-Policy", "no-referrer")
		http.Redirect(w, r, to, http.StatusSeeOther)
		return nil
	}
	cookie, err := r.Cookie(flowCookie)
	s.setFlow(w, "", -1)
	q := r.URL.Query()
	if err != nil {
		return back("/sign-in?problem=expired")
	}
	flow := strings.Split(cookie.Value, ".")
	provider := r.PathValue("provider")
	if len(flow) != 4 || flow[0] != provider || subtle.ConstantTimeCompare([]byte(flow[2]), []byte(q.Get("state"))) != 1 {
		return back("/sign-in?problem=expired")
	}
	page := "/sign-in"
	if flow[1] == "link" {
		page = "/profile"
	}
	if q.Get("code") == "" {
		return back(page + "?problem=refused")
	}
	if err := allow(s.limits.links, clientIP(r)); err != nil {
		return back(page + "?problem=failed")
	}
	failed := func(err error) error {
		var known *domain.Error
		if errors.As(err, &known) && known.Code != "" {
			return back(page + "?problem=" + url.QueryEscape(known.Code))
		}
		s.log.Error("signing in with another site", "provider", provider, "error", err)
		return back(page + "?problem=failed")
	}

	if flow[1] == "link" {
		account, err := s.accounts.Session(r.Context(), s.sessionToken(r))
		if err != nil {
			return back("/sign-in")
		}
		if err := s.logins.Link(r.Context(), account.ID, provider, q.Get("code"), flow[3]); err != nil {
			return failed(err)
		}
		return back("/profile")
	}
	arrival, err := s.logins.Arrive(r.Context(), provider, q.Get("code"), flow[3])
	if err != nil {
		return failed(err)
	}
	if arrival.Session != "" {
		s.setSession(w, arrival.Session)
		return back("/")
	}
	return back("/welcome#" + arrival.Signup)
}

func (s *server) signup(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Token string }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := allow(s.limits.links, clientIP(r)); err != nil {
		return err
	}
	who, err := s.logins.Signup(r.Context(), in.Token)
	if err != nil {
		return err
	}
	writeJSON(s.log, w, http.StatusOK, map[string]string{"email": who.Email, "firstName": who.FirstName, "lastName": who.LastName})
	return nil
}

func (s *server) completeSignup(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Token, Username, FirstName, LastName, BirthDate string }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := allow(s.limits.register, clientIP(r)); err != nil {
		return err
	}
	account, session, err := s.logins.CompleteSignup(r.Context(), in.Token, domain.Registration{
		Username: in.Username, FirstName: in.FirstName, LastName: in.LastName, BirthDate: in.BirthDate})
	if err != nil {
		return err
	}
	s.setSession(w, session)
	writeJSON(s.log, w, http.StatusOK, newSessionBody(account, session))
	return nil
}

func (s *server) listLogins(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	linked, err := s.logins.Store.Linked(r.Context(), a.ID)
	if err != nil {
		return err
	}
	body := []providerBody{}
	for _, p := range s.logins.OAuth.Providers() {
		one := providerBody{ID: p.ID, Name: p.Name}
		for _, id := range linked {
			one.Linked = one.Linked || id == p.ID
		}
		body = append(body, one)
	}
	writeJSON(s.log, w, http.StatusOK, body)
	return nil
}

func (s *server) unlink(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	if err := s.logins.Unlink(r.Context(), a, r.PathValue("provider")); err != nil {
		return err
	}
	return s.listLogins(w, r, a)
}
