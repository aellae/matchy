package httpapi

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// person signs up someone with a complete profile, without a picture.
func (s *site) person(name, gender string, place int, seeks ...string) *browser {
	s.t.Helper()
	b := s.member(name)
	b.want(200, "PUT", "/api/profile", anything{"gender": gender, "seeks": append([]string{}, seeks...),
		"bio": "I am " + name, "tags": []string{"tea", name}})
	b.want(200, "PUT", "/api/profile/location", anything{"placeId": place})
	return b
}

const idOf = `(SELECT id FROM users WHERE username = `

func (s *site) squish(from, to string) {
	s.exec(`INSERT INTO squishes VALUES (`+idOf+`$1), `+idOf+`$2), now())`, from, to)
}

func (b *browser) finds(target string) []string {
	b.t.Helper()
	var body foundBody
	if err := json.Unmarshal(b.want(200, "GET", target, nil).Body.Bytes(), &body); err != nil {
		b.t.Fatal(err)
	}
	names := []string{}
	for _, p := range body.People {
		names = append(names, p.Username)
	}
	if body.Total != len(names) {
		b.t.Errorf("%s: total %d for %v", target, body.Total, names)
	}
	return names
}

func TestSuggestionsAndSearch(t *testing.T) {
	s := newSite(t)
	anna := s.person("anna", "woman", 1, "man")
	s.person("near", "man", 2, "woman")
	s.person("open", "man", 3)
	s.person("far", "man", 4, "woman", "non-binary")
	s.person("gay", "man", 1, "man")
	s.person("bella", "woman", 1)
	s.person("squished", "man", 1, "woman")
	s.person("blocked", "man", 1, "woman")
	s.person("blocker", "man", 1, "woman")
	s.squish("anna", "squished")
	s.exec(`INSERT INTO blocks VALUES (` + idOf + `'anna'), ` + idOf + `'blocked'), now()), (` + idOf + `'blocker'), ` + idOf + `'anna'), now())`)
	unfinished := s.member("unfinished")
	unfinished.want(200, "PUT", "/api/profile", anything{"gender": "man", "seeks": []string{}, "bio": "Hi", "tags": []string{"tea"}})

	for target, want := range map[string][]string{
		"/api/suggestions": {"near", "open", "far"},
		"/api/search":      {"squished", "near", "open", "far"},
		"/api/suggestions?sort=distance&reverse=true": {"far", "open", "near"},
		"/api/suggestions?maxKm=10":                   {"near"},
		"/api/search?near=4&maxKm=10":                 {"far"},
		"/api/search?tag=open&tag=tea":                {"open"},
		"/api/search?tag=%25":                         nil,
	} {
		if want == nil {
			if e := readError(t, anna.want(422, "GET", target, nil)); e.Fields["tags"] == "" {
				t.Errorf("%s: %v", target, e)
			}
			continue
		}
		if got := anna.finds(target); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", target, got, want)
		}
	}
	for _, bad := range []string{"minAge=x", "sort=name", "minFame=200", "minAge=50&maxAge=20"} {
		anna.want(422, "GET", "/api/suggestions?"+bad, nil)
	}
	anna.want(404, "GET", "/api/search?near=999", nil)
	if e := readError(t, unfinished.want(403, "GET", "/api/suggestions", nil)); e.Code != "incomplete_profile" {
		t.Errorf("an unfinished profile: %+v", e)
	}
	s.browser().want(401, "GET", "/api/search", nil)

	body := anna.want(200, "GET", "/api/search", nil).Body.String()
	for _, private := range []string{"@example.com", "41.88", "12.46", "2000-01-31", "atitude", "irth"} {
		if strings.Contains(body, private) {
			t.Errorf("the list contains %q: %s", private, body)
		}
	}
}

func TestFameCountsPeopleOnce(t *testing.T) {
	s := newSite(t)
	anna := s.person("anna", "woman", 1)
	s.person("bob", "man", 1)
	s.person("carl", "man", 1)
	for range 3 {
		s.exec(`INSERT INTO visits (visitor_id, visited_id, visited_at) VALUES (` + idOf + `'carl'), ` + idOf + `'bob'), now())`)
	}
	s.squish("carl", "bob")
	fame := func() int {
		var body foundBody
		if err := json.Unmarshal(anna.want(200, "GET", "/api/search?tag=bob", nil).Body.Bytes(), &body); err != nil || len(body.People) != 1 {
			t.Fatal(body, err)
		}
		return body.People[0].Fame
	}
	if got := fame(); got != 27 {
		t.Errorf("one visitor who squished: %d, want 27", got)
	}
	s.exec(`INSERT INTO blocks VALUES (` + idOf + `'bob'), ` + idOf + `'carl'), now())`)
	if got := fame(); got != 20 {
		t.Errorf("a blocked pair must not count: %d, want 20", got)
	}
}

func TestMap(t *testing.T) {
	s := newSite(t)
	anna := s.person("anna", "woman", 1, "man")
	show := func(b *browser, shown bool) {
		t.Helper()
		b.want(200, "PUT", "/api/profile/map", anything{"shown": shown})
	}
	bob := s.person("bob", "man", 2)
	s.person("hidden", "man", 2)
	for _, p := range []*browser{bob, s.person("gay", "man", 2, "man"), s.person("blocker", "man", 2), s.person("squished", "man", 2)} {
		show(p, true)
	}
	s.squish("anna", "squished")
	s.exec(`INSERT INTO blocks VALUES (` + idOf + `'blocker'), ` + idOf + `'anna'), now())`)

	look := func() map[string]mapPoint {
		t.Helper()
		var body mapBody
		if err := json.Unmarshal(anna.want(200, "GET", "/api/map", nil).Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		found := map[string]mapPoint{}
		for _, p := range body.People {
			found[p.Username] = p.mapPoint
		}
		return found
	}
	first := look()
	if len(first) != 2 || first["bob"] == first["squished"] {
		t.Fatalf("on the map: %v", first)
	}
	// The same place gives the same point, however bob got there: neither his
	// position nor asking again reveals more.
	show(bob, false)
	if _, there := look()["bob"]; there {
		t.Error("bob left the map and is still on it")
	}
	show(bob, true)
	s.exec(`UPDATE profiles SET latitude = latitude + 0.01, gps_consent_at = now() WHERE user_id = ` + idOf + `'bob')`)
	if again := look()["bob"]; again != first["bob"] {
		t.Errorf("bob moved from %v to %v", first["bob"], again)
	}
	// Without a location there is nothing to show, and the consent ends.
	bob.want(200, "DELETE", "/api/profile/location", nil)
	bob.want(422, "PUT", "/api/profile/map", anything{"shown": true})
	bob.want(200, "PUT", "/api/profile/location", anything{"placeId": 2})
	if _, there := look()["bob"]; there {
		t.Error("removing the location did not end the consent")
	}
	s.member("empty").want(403, "GET", "/api/map", nil)
}
