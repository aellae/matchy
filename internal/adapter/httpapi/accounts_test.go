package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"matchy/internal/adapter/photos"
	"matchy/internal/adapter/postgres"
	"matchy/internal/adapter/postgres/pgtest"
	"matchy/internal/adapter/realtime"
	"matchy/internal/domain"
	"matchy/internal/platform/password"
	"matchy/internal/platform/wordlist"
	"matchy/internal/usecase"
	"matchy/migrations"
)

type sent struct{ kind, to, token string }

type outbox struct {
	mu   sync.Mutex
	mail []sent
}

func (o *outbox) add(s sent) { o.mu.Lock(); defer o.mu.Unlock(); o.mail = append(o.mail, s) }
func (o *outbox) Confirm(_ domain.Language, a domain.Account, token string) {
	o.add(sent{"confirm", a.Email, token})
}
func (o *outbox) AlreadyRegistered(_ domain.Language, a domain.Account) {
	o.add(sent{"already", a.Email, ""})
}
func (o *outbox) ResetPassword(_ domain.Language, a domain.Account, token string) {
	o.add(sent{"reset", a.Email, token})
}

func (o *outbox) ConfirmNewEmail(_ domain.Language, a domain.Account, token string) {
	o.add(sent{"new-email", a.Email, token})
}
func (o *outbox) EmailChanged(_ domain.Language, a domain.Account) {
	o.add(sent{"changed", a.Email, ""})
}

// last returns the newest email, and fails the test if it is another kind.
func (o *outbox) last(t *testing.T, kind string) string {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.mail) == 0 || o.mail[len(o.mail)-1].kind != kind {
		t.Fatalf("expected a %s email, have %v", kind, o.mail)
	}
	return o.mail[len(o.mail)-1].token
}

// site is a complete server on its own database, with a clock we control.
type site struct {
	t       *testing.T
	h       http.Handler
	outbox  *outbox
	uploads string
	now     time.Time
	logs    *logBook
	count   func(query string, args ...any) int
	exec    func(query string, args ...any)
}

func newSite(t *testing.T) *site {
	t.Helper()
	pool := pgtest.New(t)
	if _, err := postgres.Migrate(context.Background(), pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	words, err := wordlist.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := &site{t: t, outbox: &outbox{}, now: time.Now(), logs: &logBook{}}
	clock := func() time.Time { return s.now }
	log := slog.New(slog.NewTextHandler(s.logs, nil))
	peopleStore := postgres.People{Pool: pool}
	hub := realtime.New(realtime.Options{Log: log, BaseURL: testURL, Now: clock,
		Encode: EncodeEvent, Seen: peopleStore.SaveLastSeen})
	t.Cleanup(func() { hub.Close(context.Background()) })
	accounts := &usecase.Accounts{Store: postgres.Accounts{Pool: pool}, Mail: s.outbox, Live: hub,
		Passwords: password.New(), Common: words.Contains, Now: clock}
	if _, err := postgres.LoadPlaces(context.Background(), pool, testPlaces); err != nil {
		t.Fatal(err)
	}
	s.uploads = t.TempDir()
	files, err := photos.New(s.uploads)
	if err != nil {
		t.Fatal(err)
	}
	profiles := &usecase.Profiles{Store: postgres.Profiles{Pool: pool}, Files: files, Now: clock, Log: log}
	people := &usecase.People{Store: peopleStore, Profiles: postgres.Profiles{Pool: pool},
		News: postgres.Notifications{Pool: pool}, Live: hub, Now: clock}
	s.exec = func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(context.Background(), query, args...); err != nil {
			t.Fatal(err)
		}
	}
	s.h = New(Options{Calls: &usecase.Calls{People: people}, Dates: &usecase.Dates{Store: postgres.Dates{Pool: pool}, People: people}, Profiles: profiles, People: people, Hub: hub, Logins: &usecase.Logins{Store: postgres.Logins{Pool: pool}, Accounts: accounts, OAuth: s.fortyTwo()}, Chats: &usecase.Chats{Store: postgres.Chats{Pool: pool}, People: people}, Log: log, BaseURL: testURL, Accounts: accounts,
		Now: clock, Ping: pool.Ping, Web: fstest.MapFS{}})
	s.count = func(query string, args ...any) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	return s
}

// logBook collects the log. Sockets write to it while a test reads.
type logBook struct {
	mu   sync.Mutex
	text bytes.Buffer
}

func (l *logBook) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.text.Write(p)
}

func (l *logBook) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.text.String()
}

// browser keeps a cookie and a CSRF token, like the client does.
type browser struct {
	*site
	cookie, csrf, origin string
}

func (s *site) browser() *browser { return &browser{site: s, origin: testURL} }

func (b *browser) send(method, target string, body any) *httptest.ResponseRecorder {
	b.t.Helper()
	data, raw := body.([]byte)
	if !raw {
		var err error
		if data, err = json.Marshal(body); err != nil {
			b.t.Fatal(err)
		}
	}
	r := httptest.NewRequest(method, target, bytes.NewReader(data))
	r.Header.Set("Content-Type", "application/json")
	if b.origin != "" {
		r.Header.Set("Origin", b.origin)
	}
	if b.cookie != "" {
		r.AddCookie(&http.Cookie{Name: "__Host-matchy_session", Value: b.cookie})
	}
	if b.csrf != "" {
		r.Header.Set(csrfHeader, b.csrf)
	}
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	for _, c := range w.Result().Cookies() {
		b.cookie = c.Value
	}
	var session sessionBody
	if w.Code == http.StatusOK && target == "/api/session" && json.Unmarshal(w.Body.Bytes(), &session) == nil {
		b.csrf = session.CSRFToken
	}
	return w
}

func (b *browser) want(status int, method, target string, body any) *httptest.ResponseRecorder {
	b.t.Helper()
	w := b.send(method, target, body)
	if w.Code != status {
		b.t.Fatalf("%s %s: got %d %s, want %d", method, target, w.Code, w.Body, status)
	}
	return w
}

func (b *browser) user() string {
	b.t.Helper()
	var body sessionBody
	if err := json.Unmarshal(b.want(200, "GET", "/api/session", nil).Body.Bytes(), &body); err != nil {
		b.t.Fatal(err)
	}
	if body.User == nil {
		return ""
	}
	return body.User.Username
}

type form map[string]string

const goodPassword = "purple teapot moon"

func registration(username, email string) form {
	return form{"username": username, "email": email, "firstName": "Momo", "lastName": "Mochi",
		"birthDate": "2000-01-31", "password": goodPassword}
}

func signInForm(username, password string) form {
	return form{"username": username, "password": password}
}

func (s *site) member(username string) *browser {
	s.t.Helper()
	b := s.browser()
	b.want(202, "POST", "/api/accounts", registration(username, username+"@example.com"))
	b.want(204, "POST", "/api/accounts/confirm", form{"token": s.outbox.last(s.t, "confirm")})
	b.want(200, "POST", "/api/session", signInForm(username, goodPassword))
	return b
}

func TestFromRegistrationToSignOut(t *testing.T) {
	s := newSite(t)
	b := s.browser()
	b.want(202, "POST", "/api/accounts", registration("Momo", "Momo@example.com"))

	// Before confirming: refused, with a hint only for the right password.
	if e := readError(t, b.want(403, "POST", "/api/session", signInForm("momo", goodPassword))); e.Code != usecase.CodeUnconfirmed {
		t.Errorf("unexpected code %q", e.Code)
	}
	b.want(401, "POST", "/api/session", signInForm("momo", "something else"))

	token := s.outbox.last(t, "confirm")
	b.want(204, "POST", "/api/accounts/confirm", form{"token": token})
	b.want(404, "POST", "/api/accounts/confirm", form{"token": token})

	w := b.want(200, "POST", "/api/session", signInForm("mOmO", goodPassword))
	cookie := w.Header().Get("Set-Cookie")
	for _, flag := range []string{"__Host-", "HttpOnly", "Secure", "SameSite=Lax", "Path=/"} {
		if !strings.Contains(cookie, flag) {
			t.Errorf("the cookie lacks %s: %s", flag, cookie)
		}
	}
	if b.user() != "Momo" {
		t.Error("the session should know who is signed in")
	}
	old := *b
	b.want(204, "DELETE", "/api/session", nil)
	if b.cookie != "" || b.user() != "" {
		t.Error("signing out should end the session")
	}
	if old.user() != "" {
		t.Error("a copy of the old cookie must not work any more")
	}

	if n := s.count(`SELECT count(*) FROM users WHERE password_hash LIKE '%' || $1 || '%' OR password_hash NOT LIKE '$argon2id$%'`, goodPassword); n != 0 {
		t.Error("the password isn't hashed")
	}
	if strings.Contains(s.logs.String(), token) || strings.Contains(s.logs.String(), goodPassword) {
		t.Error("a secret is in the log")
	}
}

func TestRegistrationConflicts(t *testing.T) {
	s := newSite(t)
	s.member("momo")
	b := s.browser()

	e := readError(t, b.want(409, "POST", "/api/accounts", registration("MOMO", "other@example.com")))
	if e.Fields["username"] == "" {
		t.Error("a taken username should be named")
	}
	// A taken email looks like success from outside; its owner gets an email.
	w := b.want(202, "POST", "/api/accounts", registration("newname", "MOMO@example.com"))
	if w.Body.Len() != 0 {
		t.Errorf("unexpected body %s", w.Body)
	}
	s.outbox.last(t, "already")
	if n := s.count(`SELECT count(*) FROM users`); n != 1 {
		t.Errorf("%d users", n)
	}

	// An unconfirmed registration can be repeated, for example after a typo.
	b.want(202, "POST", "/api/accounts", registration("yuki", "yuki@example.com"))
	first := s.outbox.last(t, "confirm")
	b.want(202, "POST", "/api/accounts", registration("yuki", "yuki@example.com"))
	b.want(404, "POST", "/api/accounts/confirm", form{"token": first})
	b.want(204, "POST", "/api/accounts/confirm", form{"token": s.outbox.last(t, "confirm")})
}

func TestRegistrationIsValidated(t *testing.T) {
	b := newSite(t).browser()
	e := readError(t, b.want(422, "POST", "/api/accounts", form{"password": "Password123!"}))
	for _, field := range []string{"username", "email", "firstName", "lastName", "birthDate", "password"} {
		if e.Fields[field] == "" {
			t.Errorf("%s has no message", field)
		}
	}
	for _, common := range []string{"Farfalla99", "schmetterling", "papillon!", "Contraseña1", "p4ssw0rd!"} {
		f := registration("momo", "momo@example.com")
		f["password"] = common
		if e := readError(t, b.want(422, "POST", "/api/accounts", f)); e.Fields["password"] == "" {
			t.Errorf("%s was accepted", common)
		}
	}
	f := registration("momo", "momo@example.com")
	f["confirmed"] = "true"
	b.want(422, "POST", "/api/accounts", f)
}

func TestConfirmationLinks(t *testing.T) {
	s := newSite(t)
	b := s.browser()
	b.want(202, "POST", "/api/accounts", registration("momo", "momo@example.com"))
	first := s.outbox.last(t, "confirm")
	b.want(202, "POST", "/api/accounts/confirmation", form{"email": "momo@example.com"})
	second := s.outbox.last(t, "confirm")
	b.want(404, "POST", "/api/accounts/confirm", form{"token": first})
	s.now = s.now.Add(25 * time.Hour)
	b.want(404, "POST", "/api/accounts/confirm", form{"token": second})

	count := len(s.outbox.mail)
	b.want(202, "POST", "/api/accounts/confirmation", form{"email": "nobody@example.com"})
	if len(s.outbox.mail) != count {
		t.Error("an unknown address got an email")
	}
}

func TestPasswordReset(t *testing.T) {
	s := newSite(t)
	b := s.member("momo")
	other := s.browser()

	known := other.want(202, "POST", "/api/password/forgotten", form{"email": "Momo@example.com"})
	token := s.outbox.last(t, "reset")
	count := len(s.outbox.mail)
	unknown := other.want(202, "POST", "/api/password/forgotten", form{"email": "nobody@example.com"})
	if known.Body.String() != unknown.Body.String() || len(s.outbox.mail) != count {
		t.Error("an unknown address must look the same and get no email")
	}
	other.want(422, "POST", "/api/password/forgotten", form{"email": "nonsense"})

	// A confirmation can't be done with a reset link, nor a weak password.
	other.want(404, "POST", "/api/accounts/confirm", form{"token": token})
	other.want(422, "POST", "/api/password", form{"token": token, "password": "Password123!"})
	const changed = "seven quiet lanterns"
	other.want(204, "POST", "/api/password", form{"token": token, "password": changed})
	other.want(404, "POST", "/api/password", form{"token": token, "password": changed})

	if b.user() != "" {
		t.Error("a reset must end the other sessions")
	}
	other.want(401, "POST", "/api/session", signInForm("momo", goodPassword))
	other.want(200, "POST", "/api/session", signInForm("momo", changed))

	other.want(204, "DELETE", "/api/session", nil)
	other.want(202, "POST", "/api/password/forgotten", form{"email": "momo@example.com"})
	s.now = s.now.Add(61 * time.Minute)
	other.want(404, "POST", "/api/password", form{"token": s.outbox.last(t, "reset"), "password": changed})
}

func TestForgedRequestsAreRefused(t *testing.T) {
	s := newSite(t)
	b := s.member("momo")
	for name, change := range map[string]func(*browser){
		"other site":  func(b *browser) { b.origin = "https://evil.example" },
		"no origin":   func(b *browser) { b.origin = "" },
		"null origin": func(b *browser) { b.origin = "null" },
		"no token":    func(b *browser) { b.csrf = "" },
		"wrong token": func(b *browser) { b.csrf = strings.Repeat("0", 64) },
	} {
		forged := *b
		change(&forged)
		if w := forged.send("DELETE", "/api/session", nil); w.Code != http.StatusForbidden {
			t.Errorf("%s: got %d", name, w.Code)
		}
	}
	if b.user() != "momo" {
		t.Error("a forged request ended the session")
	}
}

func TestSessionExpires(t *testing.T) {
	s := newSite(t)
	b := s.member("momo")
	s.now = s.now.Add(usecase.SessionLife + time.Second)
	if b.user() != "" || b.cookie != "" {
		t.Error("an expired session should be gone, with its cookie")
	}
	b.want(200, "POST", "/api/session", signInForm("momo", goodPassword))
}

func TestGuessingIsLimited(t *testing.T) {
	s := newSite(t)
	b := s.member("momo")
	b.want(204, "DELETE", "/api/session", nil)
	for range 10 {
		b.want(401, "POST", "/api/session", signInForm("momo", "wrong password"))
	}
	b.want(429, "POST", "/api/session", signInForm("MOMO ", goodPassword))
	b.want(401, "POST", "/api/session", signInForm("someone", "wrong password"))
	s.now = s.now.Add(16 * time.Minute)
	b.want(200, "POST", "/api/session", signInForm("momo", goodPassword))

	b = s.browser()
	for range 5 {
		b.want(202, "POST", "/api/password/forgotten", form{"email": "nobody@example.com"})
	}
	b.want(429, "POST", "/api/password/forgotten", form{"email": "nobody@example.com"})
}

func TestSQLInjectionIsJustText(t *testing.T) {
	s := newSite(t)
	s.member("momo")
	b := s.browser()
	for i, attack := range []string{"' OR '1'='1", "momo'--", `"; DROP TABLE users; --`, "momo' UNION SELECT NULL--", "momo\x00"} {
		if w := b.send("POST", "/api/session", signInForm(attack, attack)); w.Code != http.StatusUnauthorized {
			t.Errorf("attack %d: got %d %s", i, w.Code, w.Body)
		}
		if w := b.send("POST", "/api/accounts/confirm", form{"token": attack}); w.Code != http.StatusNotFound {
			t.Errorf("attack %d as a token: got %d %s", i, w.Code, w.Body)
		}
	}
	if n := s.count(`SELECT count(*) FROM users`); n != 1 {
		t.Errorf("%d users", n)
	}
}

func TestTwoRegistrationsAtOnce(t *testing.T) {
	s := newSite(t)
	var wg sync.WaitGroup
	codes := make([]int, 6)
	for i := range codes {
		wg.Go(func() {
			codes[i] = s.browser().send("POST", "/api/accounts", registration("momo", fmt.Sprintf("m%d@example.com", i))).Code
		})
	}
	wg.Wait()
	accepted := 0
	for _, code := range codes {
		if code == 202 {
			accepted++
		} else if code != 409 {
			t.Errorf("got %d", code)
		}
	}
	if accepted != 1 {
		t.Errorf("%d people got the same username", accepted)
	}
}
