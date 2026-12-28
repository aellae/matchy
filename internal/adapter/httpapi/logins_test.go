package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"matchy/internal/adapter/oauth"
)

// fortyTwo is a small stand-in for the real site. The code is the user it
// belongs to: "id email".
func (s *site) fortyTwo() *oauth.Client {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /oauth/token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("client_secret") != "secret" || r.FormValue("code") == "bad" ||
			r.FormValue("redirect_uri") != testURL+"/api/oauth/42/callback" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": r.FormValue("code")})
	})
	mux.HandleFunc("GET /v2/me", func(w http.ResponseWriter, r *http.Request) {
		id, email, _ := strings.Cut(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), " ")
		_ = json.NewEncoder(w).Encode(map[string]any{"id": json.Number(id), "email": email, "first_name": "Zoë <3", "last_name": "Rossi"})
	})
	fake := httptest.NewServer(mux)
	s.t.Cleanup(fake.Close)
	return oauth.New(oauth.Options{BaseURL: testURL, FortyTwoURL: fake.URL, FortyTwo: oauth.Credentials{ID: "id", Secret: "secret"}})
}

// passes goes to 42 and back, and returns where the browser ends up.
func (b *browser) passes(start, code string, tamper func(state string) string) string {
	b.t.Helper()
	first := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/api/oauth/42/start"+start, nil)
	b.h.ServeHTTP(first, r)
	to, err := url.Parse(first.Header().Get("Location"))
	if err != nil || first.Code != http.StatusSeeOther {
		b.t.Fatalf("start: %d %v", first.Code, err)
	}
	state := to.Query().Get("state")
	if tamper != nil {
		state = tamper(state)
	}
	r = httptest.NewRequest("GET", "/api/oauth/42/callback?state="+url.QueryEscape(state)+"&code="+url.QueryEscape(code), nil)
	for _, c := range first.Result().Cookies() {
		r.AddCookie(c)
	}
	if b.cookie != "" {
		r.AddCookie(&http.Cookie{Name: "__Host-matchy_session", Value: b.cookie})
	}
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	for _, c := range w.Result().Cookies() {
		if c.Name == "__Host-matchy_session" {
			b.cookie = c.Value
		}
	}
	return w.Header().Get("Location")
}

func TestSigningInWith42(t *testing.T) {
	s := newSite(t)
	zoe := s.browser()
	to := zoe.passes("", "7 zoe@student.42.fr", nil)
	token, found := strings.CutPrefix(to, "/welcome#")
	if !found || zoe.user() != "" {
		t.Fatalf("someone new goes to %s", to)
	}
	if got := zoe.want(200, "POST", "/api/oauth/signup", form{"token": token}).Body.String(); !strings.Contains(got, `"firstName":"Zoë"`) {
		t.Errorf("the form starts with %s", got)
	}
	details := form{"token": token, "username": "x", "firstName": "Zoë", "lastName": "Rossi", "birthDate": "2015-01-01"}
	if e := readError(t, zoe.want(422, "POST", "/api/oauth/signup/complete", details)); e.Fields["username"] == "" || e.Fields["birthDate"] == "" {
		t.Errorf("fields: %v", e.Fields)
	}
	details["username"], details["birthDate"] = "zoe", "2000-01-31"
	zoe.want(200, "POST", "/api/oauth/signup/complete", details)
	if zoe.user() != "zoe" {
		t.Error("a new account should be signed in")
	}
	zoe.want(404, "POST", "/api/oauth/signup", form{"token": token})

	// Next time she is in at once.
	again := s.browser()
	if to := again.passes("", "7 other@student.42.fr", nil); to != "/" || again.user() != "zoe" {
		t.Errorf("the second time leads to %s as %q", to, again.user())
	}
	// Without a password, this must stay.
	again.want(409, "DELETE", "/api/profile/logins/42", nil)
	// An empty password hash never opens anything.
	s.browser().want(401, "POST", "/api/session", signInForm("zoe", ""))
}

func TestLinking42(t *testing.T) {
	s := newSite(t)
	momo := s.member("momo")
	// The same email isn't enough: the owner has to sign in first.
	stranger := s.browser()
	if to := stranger.passes("", "9 momo@example.com", nil); to != "/sign-in?problem=known_email" || stranger.user() != "" {
		t.Errorf("a known email leads to %s", to)
	}
	if to := momo.passes("?link=true", "9 whoever@student.42.fr", nil); to != "/profile" {
		t.Errorf("linking leads to %s", to)
	}
	if to := stranger.passes("", "9 x@student.42.fr", nil); to != "/" || stranger.user() != "momo" {
		t.Errorf("after linking: %s as %q", to, stranger.user())
	}
	yuki := s.member("yuki")
	if to := yuki.passes("?link=true", "9 x@student.42.fr", nil); to != "/profile?problem=taken" {
		t.Errorf("linking twice leads to %s", to)
	}
	if to := s.browser().passes("?link=true", "11 x@student.42.fr", nil); to != "/sign-in" {
		t.Errorf("linking without a session leads to %s", to)
	}
	if got := momo.want(200, "DELETE", "/api/profile/logins/42", nil).Body.String(); !strings.Contains(got, `"linked":false`) {
		t.Errorf("after unlinking: %s", got)
	}
}

func TestForgedOAuth(t *testing.T) {
	s := newSite(t)
	b := s.browser()
	if to := b.passes("", "7 zoe@student.42.fr", func(string) string { return "guess" }); to != "/sign-in?problem=expired" {
		t.Errorf("a wrong state leads to %s", to)
	}
	w := b.send("GET", "/api/oauth/42/callback?state=&code=x", nil)
	if to := w.Header().Get("Location"); to != "/sign-in?problem=expired" {
		t.Errorf("no cookie leads to %s", to)
	}
	if to := b.passes("", "", nil); to != "/sign-in?problem=refused" {
		t.Errorf("a refusal leads to %s", to)
	}
	if to := b.passes("", "bad", nil); to != "/sign-in?problem=failed" {
		t.Errorf("a bad code leads to %s", to)
	}
	b.want(404, "GET", "/api/oauth/google/start", nil)
	if n := s.count(`SELECT count(*) FROM oauth_signups`); n != 0 {
		t.Errorf("%d signups stored", n)
	}
}
