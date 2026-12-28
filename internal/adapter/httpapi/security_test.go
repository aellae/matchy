package httpapi

import (
	"net/url"
	"strings"
	"testing"
)

// Whatever arrives, the answer is never an error of ours, and nothing leaks.
func TestOddRequestsNeverBreakTheServer(t *testing.T) {
	s := newSite(t)
	anna := s.pictured("anna", "woman", 1)
	s.pictured("bob", "man", 1)
	s.squish("anna", "bob")
	s.squish("bob", "anna")
	odd := []string{"", "0", "-1", "99999999999", "9223372036854775807", "99999999999999999999", "1.5", "NaN", "\x00", "a\x00b",
		"' OR 1=1 --", "'; DROP TABLE users; --", `\`, "%", "_", "\xff\xfe", "<script>alert(1)</script>", "../../etc/passwd",
		"$1", "null", "{}", strings.Repeat("a", 5000), "💚", "\u202e"}

	check := func(method, target string, body any) {
		t.Helper()
		w := anna.send(method, target, body)
		if w.Code >= 500 {
			t.Errorf("%s %.90q: %d", method, target, w.Code)
		}
		for _, leak := range []string{"SQLSTATE", "pgx", "goroutine", "syntax error", "internal/"} {
			if strings.Contains(w.Body.String(), leak) {
				t.Errorf("%s %.90q shows %q: %s", method, target, leak, w.Body)
			}
		}
	}
	for _, v := range odd {
		q, p := url.QueryEscape(v), url.PathEscape(v)
		if v == "" || strings.HasPrefix(v, "..") {
			p = "%20" // The router cleans these addresses itself.
		}
		for _, name := range []string{"minAge", "maxAge", "minFame", "maxFame", "maxKm", "minCommon", "tag", "sort", "reverse", "near", "offset"} {
			check("GET", "/api/search?"+name+"="+q, nil)
			check("GET", "/api/suggestions?"+name+"="+q, nil)
		}
		for _, target := range []string{"/api/tags?q=" + q, "/api/places?q=" + q, "/api/photos/" + p, "/api/people/" + p,
			"/api/encounters/" + p, "/api/chats/" + p, "/api/chats/bob?before=" + q} {
			check("GET", target, nil)
		}
		for _, action := range []string{"/squish", "/block", "/report"} {
			check("PUT", "/api/people/"+p+action, nil)
			check("DELETE", "/api/people/"+p+action, nil)
		}
		check("DELETE", "/api/profile/photos/"+p, nil)
		check("PUT", "/api/profile/photos/"+p+"/main", nil)
		check("POST", "/api/chats/bob", anything{"text": v})
		check("POST", "/api/profile/photos", []byte(v))
		check("PUT", "/api/profile", anything{"gender": v, "seeks": []string{v}, "bio": v, "tags": []string{v}})
		check("PUT", "/api/profile/name", anything{"firstName": v, "lastName": v})
		check("POST", "/api/session", signInForm(v, v))
		check("POST", "/api/accounts", registration(v, v))
	}
	for _, body := range []string{`{"placeId":99999999999}`, `{"placeId":-5}`, `{"latitude":1e400,"longitude":0}`, `{"latitude":91,"longitude":0}`, `[]`, `"`, ``} {
		check("PUT", "/api/profile/location", []byte(body))
	}
	for _, body := range []string{`{"ids":null}`, `{"ids":[-1,9223372036854775807]}`, `{"ids":["1"]}`} {
		check("POST", "/api/notifications/read", []byte(body))
	}
	if n := s.count(`SELECT count(*) FROM users`); n != 2 {
		t.Errorf("%d users left", n)
	}
	if strings.Contains(s.logs.String(), "DROP TABLE") {
		t.Error("the log repeats what users send")
	}
}

// No change works without the CSRF token or from another site, on any route.
func TestEveryChangeIsProtected(t *testing.T) {
	s := newSite(t)
	anna := s.person("anna", "woman", 1)
	s.person("bob", "man", 1)
	for _, call := range [][2]string{
		{"DELETE", "/api/session"}, {"PUT", "/api/profile"}, {"PUT", "/api/profile/name"}, {"POST", "/api/profile/email"},
		{"PUT", "/api/profile/location"}, {"DELETE", "/api/profile/location"}, {"POST", "/api/profile/photos"},
		{"POST", "/api/people/bob/visits"}, {"PUT", "/api/people/bob/squish"}, {"DELETE", "/api/people/bob/squish"},
		{"PUT", "/api/people/bob/block"}, {"DELETE", "/api/people/bob/block"}, {"PUT", "/api/people/bob/report"},
		{"POST", "/api/notifications/read"}, {"POST", "/api/chats/bob"}, {"POST", "/api/chats/bob/read"},
	} {
		forged, elsewhere, nobody := *anna, *anna, s.browser()
		forged.csrf, elsewhere.origin = "", "https://evil.example"
		forged.want(403, call[0], call[1], anything{})
		elsewhere.want(403, call[0], call[1], anything{})
		if call[1] != "/api/session" {
			nobody.want(401, call[0], call[1], anything{})
		}
	}
}
