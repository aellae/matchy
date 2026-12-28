package httpapi

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"matchy/internal/domain"
)

func testPlaces() ([]domain.Place, error) {
	return []domain.Place{
		{ID: 1, Name: "Rome", Region: "Lazio", Country: "Italy", Point: domain.Point{Latitude: 41.8919, Longitude: 12.5113}, Population: 2318895, SearchNames: []string{"rome", "roma"}},
		{ID: 2, Name: "Trastevere", Region: "Lazio", Country: "Italy", Point: domain.Point{Latitude: 41.8872, Longitude: 12.4673}, Population: 12962, District: true, SearchNames: []string{"trastevere"}},
		{ID: 3, Name: "Romano", Region: "Veneto", Country: "Italy", Point: domain.Point{Latitude: 45.8, Longitude: 11.8}, Population: 9000000, SearchNames: []string{"romano"}},
		{ID: 4, Name: "Suva", Region: "Central", Country: "Fiji", Point: domain.Point{Latitude: -18.14, Longitude: 178.44}, Population: 77366, SearchNames: []string{"suva"}},
	}, nil
}

func profileOf(t *testing.T, body *bytes.Buffer) ownProfile {
	t.Helper()
	var p ownProfile
	if err := json.Unmarshal(body.Bytes(), &p); err != nil {
		t.Fatalf("not a profile: %s", body)
	}
	return p
}

type anything map[string]any

func details() anything {
	return anything{"gender": "woman", "seeks": []string{"man"}, "bio": "I like tea.", "tags": []string{"#Tea", "geek"}}
}

func smallPicture(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 120, 120))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestCompletingAProfile(t *testing.T) {
	s := newSite(t)
	b := s.member("momo")
	p := profileOf(t, b.want(200, "GET", "/api/profile", nil).Body)
	if !slices.Equal(p.Missing, []string{"bio", "gender", "location", "tags"}) || p.Email != "momo@example.com" || p.Age < 26 {
		t.Errorf("a new profile: %+v", p)
	}
	p = profileOf(t, b.want(200, "PUT", "/api/profile", details()).Body)
	if !slices.Equal(p.Missing, []string{"location"}) || !slices.Equal(p.Tags, []string{"geek", "tea"}) || len(p.Seeks) != 1 {
		t.Errorf("after saving: %+v", p)
	}
	p = profileOf(t, b.want(200, "PUT", "/api/profile/location", anything{"placeId": 1}).Body)
	if len(p.Missing) != 0 || p.Location.Place.Label != "Rome, Lazio, Italy" || p.Location.GPS {
		t.Errorf("after choosing a place: %+v", p)
	}

	// Saving again replaces the lists, and tags are shared between people.
	d := details()
	d["tags"], d["seeks"] = []string{"tea"}, []string{}
	p = profileOf(t, b.want(200, "PUT", "/api/profile", d).Body)
	if !slices.Equal(p.Tags, []string{"tea"}) || p.Seeks == nil || len(p.Seeks) != 0 {
		t.Errorf("after changing: %+v", p)
	}
	other := s.member("yuki")
	other.want(200, "PUT", "/api/profile", details())
	if n := s.count(`SELECT count(*) FROM tags WHERE name = 'tea'`); n != 1 {
		t.Errorf("tea exists %d times", n)
	}
	if got := strings.TrimSpace(other.want(200, "GET", "/api/tags?q=%23T", nil).Body.String()); got != `["tea"]` {
		t.Errorf("suggested tags: %s", got)
	}

	e := readError(t, b.want(422, "PUT", "/api/profile", anything{"gender": "cat"}))
	if e.Fields["gender"] == "" || e.Fields["bio"] == "" || e.Fields["tags"] == "" {
		t.Errorf("fields: %v", e.Fields)
	}

	p = profileOf(t, b.want(200, "PUT", "/api/profile/name", anything{"firstName": "Zoë", "lastName": "Rossi"}).Body)
	if p.FirstName != "Zoë" || p.LastName != "Rossi" {
		t.Errorf("names: %+v", p)
	}
	b.want(422, "PUT", "/api/profile/name", anything{"firstName": "<b>", "lastName": "Rossi"})
}

func TestLocation(t *testing.T) {
	s := newSite(t)
	b := s.member("momo")
	w := b.want(200, "PUT", "/api/profile/location", anything{"latitude": 41.889512, "longitude": 12.470388})
	p := profileOf(t, w.Body)
	if p.Location.Place.Label != "Trastevere, Lazio, Italy" || !p.Location.GPS {
		t.Errorf("got %+v", p.Location)
	}
	if strings.Contains(w.Body.String(), "41.8") {
		t.Error("coordinates don't belong in an answer")
	}
	stored := `SELECT count(*) FROM profiles WHERE latitude = 41.89 AND longitude = 12.47 AND gps_consent_at IS NOT NULL`
	if s.count(stored) != 1 {
		t.Error("the position should be stored rounded, with the moment of consent")
	}

	// Choosing by hand withdraws the consent and drops the position.
	b.want(200, "PUT", "/api/profile/location", anything{"placeId": 1})
	if s.count(stored) != 0 || s.count(`SELECT count(*) FROM profiles WHERE gps_consent_at IS NOT NULL`) != 0 {
		t.Error("the old position is still there")
	}
	if p := profileOf(t, b.want(200, "DELETE", "/api/profile/location", nil).Body); p.Location != nil {
		t.Errorf("got %+v", p.Location)
	}

	// Across the date line, far from the index's first guess.
	p = profileOf(t, b.want(200, "PUT", "/api/profile/location", anything{"latitude": -18, "longitude": -179.9}).Body)
	if p.Location.Place.Label != "Suva, Central, Fiji" {
		t.Errorf("got %+v", p.Location)
	}

	for _, bad := range []anything{{}, {"latitude": 1}, {"latitude": 91, "longitude": 0}, {"placeId": 1, "latitude": 1, "longitude": 1}} {
		b.want(422, "PUT", "/api/profile/location", bad)
	}
	b.want(404, "PUT", "/api/profile/location", anything{"placeId": 999})
}

func TestSearchingPlaces(t *testing.T) {
	b := newSite(t).member("momo")
	for query, want := range map[string]string{
		"roma":   `[{"id":1,"label":"Rome, Lazio, Italy"},{"id":3,"label":"Romano, Veneto, Italy"}]`,
		"TRAST":  `[{"id":2,"label":"Trastevere, Lazio, Italy"}]`,
		"%25%25": `[]`, "__": `[]`, "x": `[]`, "%00%00": `[]`, "'%3B--": `[]`,
	} {
		if got := strings.TrimSpace(b.want(200, "GET", "/api/places?q="+query, nil).Body.String()); got != want {
			t.Errorf("%s: got %s", query, got)
		}
	}
}

func TestPhotos(t *testing.T) {
	s := newSite(t)
	b, other := s.member("momo"), s.member("yuki")
	b.want(422, "POST", "/api/profile/photos", []byte("<svg onload=alert(1)>"))
	var p ownProfile
	for range 5 {
		p = profileOf(t, b.want(200, "POST", "/api/profile/photos", smallPicture(t)).Body)
	}
	b.want(409, "POST", "/api/profile/photos", smallPicture(t))

	third := p.Photos[2]
	w := b.want(200, "GET", "/api/photos/"+third, nil)
	if w.Header().Get("Content-Type") != "image/jpeg" || !strings.HasPrefix(w.Header().Get("Cache-Control"), "private") {
		t.Errorf("headers: %v", w.Header())
	}
	p = profileOf(t, b.want(200, "PUT", "/api/profile/photos/"+third+"/main", nil).Body)
	if p.Photos[0] != third || len(p.Photos) != 5 {
		t.Errorf("the chosen picture should come first: %v", p.Photos)
	}

	// Pictures of others can be seen, but not changed.
	other.want(200, "GET", "/api/photos/"+third, nil)
	other.want(404, "DELETE", "/api/profile/photos/"+third, nil)
	other.want(404, "PUT", "/api/profile/photos/"+third+"/main", nil)
	s.browser().want(401, "GET", "/api/photos/"+third, nil)
	for _, id := range []string{"nope", "%00", "..%2F..%2Fgo.mod"} {
		b.want(404, "GET", "/api/photos/"+id, nil)
		b.want(404, "DELETE", "/api/profile/photos/"+id, nil)
	}

	p = profileOf(t, b.want(200, "DELETE", "/api/profile/photos/"+third, nil).Body)
	if len(p.Photos) != 4 || slices.Contains(p.Photos, third) {
		t.Errorf("after removing: %v", p.Photos)
	}
	b.want(404, "GET", "/api/photos/"+third, nil)
	if files, err := os.ReadDir(s.uploads); err != nil || len(files) != 4 {
		t.Errorf("%d files, error %v", len(files), err)
	}
}

func TestUploadsAtOnceRespectTheLimit(t *testing.T) {
	s := newSite(t)
	b := s.member("momo")
	picture := smallPicture(t)
	var wg sync.WaitGroup
	for range 12 {
		same := *b
		wg.Go(func() { same.send("POST", "/api/profile/photos", picture) })
	}
	wg.Wait()
	files, err := os.ReadDir(s.uploads)
	if n := s.count(`SELECT count(*) FROM photos`); n != 5 || err != nil || len(files) != 5 {
		t.Errorf("%d pictures and %d files, error %v", n, len(files), err)
	}
}

func TestChangingTheEmail(t *testing.T) {
	s := newSite(t)
	b, other := s.member("momo"), s.member("yuki")
	ask := func(b *browser, status int, email, password string) *errorBody {
		w := b.want(status, "POST", "/api/profile/email", form{"email": email, "password": password})
		if status == 202 {
			return nil
		}
		e := readError(t, w)
		return &e
	}
	if e := ask(b, 422, "new@example.com", "wrong password"); e.Fields["password"] == "" {
		t.Errorf("fields: %v", e.Fields)
	}
	ask(b, 422, "MOMO@example.com", goodPassword)

	ask(b, 202, "yuki@example.com", goodPassword)
	s.outbox.last(t, "already") // The owner is told, the asker isn't.

	ask(b, 202, "new@example.com", goodPassword)
	token := s.outbox.last(t, "new-email")
	if p := profileOf(t, b.want(200, "GET", "/api/profile", nil).Body); p.Email != "momo@example.com" {
		t.Error("the address must not change before it is confirmed")
	}
	// Someone else is faster with the same address.
	ask(other, 202, "new@example.com", goodPassword)
	faster := s.outbox.last(t, "new-email")
	s.browser().want(204, "POST", "/api/email/confirm", form{"token": faster})
	s.outbox.last(t, "changed")
	if to := s.outbox.mail[len(s.outbox.mail)-1].to; to != "yuki@example.com" {
		t.Errorf("the old address should be told, not %s", to)
	}
	b.want(409, "POST", "/api/email/confirm", form{"token": token})
	b.want(404, "POST", "/api/email/confirm", form{"token": faster})
	if p := profileOf(t, other.want(200, "GET", "/api/profile", nil).Body); p.Email != "new@example.com" {
		t.Errorf("email is %s", p.Email)
	}
}

func TestProfileNeedsASession(t *testing.T) {
	b := newSite(t).browser()
	for _, route := range []string{"GET /api/profile", "PUT /api/profile", "PUT /api/profile/name", "POST /api/profile/email",
		"PUT /api/profile/location", "DELETE /api/profile/location", "POST /api/profile/photos",
		"GET /api/tags", "GET /api/places"} {
		method, target, _ := strings.Cut(route, " ")
		if w := b.send(method, target, anything{}); w.Code != http.StatusUnauthorized {
			t.Errorf("%s: got %d", route, w.Code)
		}
	}
}

func TestArrangingAndEditingPictures(t *testing.T) {
	s := newSite(t)
	anna, bob := s.member("anna"), s.member("bob")
	for range 3 {
		anna.want(200, "POST", "/api/profile/photos", smallPicture(t))
	}
	ids := profileOf(t, anna.want(200, "GET", "/api/profile", nil).Body).Photos
	turned := []string{ids[2], ids[0], ids[1]}
	if got := profileOf(t, anna.want(200, "PUT", "/api/profile/photos/order", anything{"ids": turned}).Body).Photos; !slices.Equal(got, turned) {
		t.Errorf("order: %v, want %v", got, turned)
	}
	for _, wrong := range [][]string{{}, ids[:2], {ids[0], ids[0], ids[1]}} {
		anna.want(409, "PUT", "/api/profile/photos/order", anything{"ids": wrong})
	}
	bob.want(409, "PUT", "/api/profile/photos/order", anything{"ids": ids})
	anna.want(422, "PUT", "/api/profile/photos/order", anything{"ids": []string{"x"}})

	edit := anything{"turns": 1, "x": 0, "y": 0, "width": 1, "height": 1, "filter": "warm"}
	bob.want(404, "POST", "/api/profile/photos/"+ids[0]+"/edit", edit)
	got := profileOf(t, anna.want(200, "POST", "/api/profile/photos/"+ids[0]+"/edit", edit).Body).Photos
	if got[1] == ids[0] || got[0] != turned[0] || got[2] != turned[2] {
		t.Errorf("after editing: %v, before %v", got, turned)
	}
	anna.want(404, "GET", "/api/photos/"+ids[0], nil)
	anna.want(200, "GET", "/api/photos/"+got[1], nil)
	if files, err := os.ReadDir(s.uploads); err != nil || len(files) != 3 {
		t.Errorf("%d files, error %v", len(files), err)
	}
	for _, bad := range []anything{
		{"turns": 4, "width": 1, "height": 1, "filter": "none"}, {"turns": -1, "width": 1, "height": 1, "filter": "none"},
		{"x": 0.5, "width": 1, "height": 1, "filter": "none"}, {"width": 0, "height": 1, "filter": "none"},
		{"width": 1, "height": 1, "filter": "../x"}, {"width": 0.5, "height": 0.5, "filter": "none"},
	} {
		anna.want(422, "POST", "/api/profile/photos/"+got[0]+"/edit", bad)
	}
}

func TestPreferences(t *testing.T) {
	s := newSite(t)
	anna := s.person("anna", "woman", 1)
	s.person("bob", "man", 1)
	path := "/api/profile/preferences"
	p := profileOf(t, anna.want(200, "PUT", path, anything{"minAge": 90, "maxAge": 99, "maxKm": 5}).Body)
	if got := p.Preferences; *got.MinAge != 90 || *got.MaxAge != 99 || *got.MaxKm != 5 {
		t.Errorf("saved: %+v", got)
	}
	// They are private, and hide anna from nobody.
	bob := s.browser()
	bob.want(200, "POST", "/api/session", signInForm("bob", goodPassword))
	if body := bob.want(200, "GET", "/api/people/anna", nil).Body.String(); strings.Contains(body, "minAge") || strings.Contains(body, "preferences") {
		t.Errorf("bob sees them: %s", body)
	}
	if got := bob.finds("/api/suggestions"); !slices.Equal(got, []string{"anna"}) {
		t.Errorf("bob finds %v", got)
	}

	for field, bad := range map[string]anything{
		"minAge": {"minAge": 17}, "maxAge": {"minAge": 40, "maxAge": 30}, "maxKm": {"maxKm": 0},
	} {
		if e := readError(t, anna.want(422, "PUT", path, bad)); e.Fields[field] == "" {
			t.Errorf("%v: %+v", bad, e)
		}
	}
	// What is left out has no limit.
	p = profileOf(t, anna.want(200, "PUT", path, anything{"maxKm": 50}).Body)
	if got := p.Preferences; got.MinAge != nil || got.MaxAge != nil || *got.MaxKm != 50 {
		t.Errorf("after clearing: %+v", got)
	}
	s.browser().want(401, "PUT", path, anything{})
}
