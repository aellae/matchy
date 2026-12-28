package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func read[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("%s: %v", w.Body, err)
	}
	return v
}

// pictured is a person who may squish.
func (s *site) pictured(name, gender string, place int, seeks ...string) *browser {
	s.t.Helper()
	b := s.person(name, gender, place, seeks...)
	b.want(200, "POST", "/api/profile/photos", smallPicture(s.t))
	return b
}

func (b *browser) looks(name string) strangerBody {
	b.t.Helper()
	return read[strangerBody](b.t, b.want(200, "GET", "/api/people/"+name, nil))
}

// news lists what the unread notifications say, newest first.
func (b *browser) news() []string {
	b.t.Helper()
	got := []string{}
	for _, n := range read[[]notificationBody](b.t, b.want(200, "GET", "/api/notifications", nil)) {
		if !n.Read {
			got = append(got, string(n.Kind)+" "+n.Username)
		}
	}
	if n := read[unreadBody](b.t, b.want(200, "GET", "/api/unread", nil)); n.Notifications != len(got) {
		b.t.Errorf("the count says %d, the list %v", n.Notifications, got)
	}
	return got
}

func (b *browser) hears(want ...string) {
	b.t.Helper()
	if got := b.news(); !slices.Equal(got, want) {
		b.t.Errorf("news: %v, want %v", got, want)
	}
}

func TestFromVisitToMatchAndBack(t *testing.T) {
	s := newSite(t)
	anna, bob := s.pictured("anna", "woman", 1), s.pictured("bob", "man", 2)

	p := read[strangerBody](t, anna.want(200, "POST", "/api/people/bob/visits", nil))
	if p.LastName != "Mochi" || p.Bio != "I am bob" || len(p.Photos) != 1 || *p.Km != 4 || p.Squished || p.Online {
		t.Errorf("bob as anna sees him: %+v", p)
	}
	s.now = s.now.Add(time.Minute)
	anna.want(200, "POST", "/api/people/BOB/visits", nil)
	if n := s.count(`SELECT count(*) FROM visits`); n != 2 {
		t.Errorf("%d visits stored", n)
	}
	bob.hears("visit anna") // Refreshed, not doubled.

	s.now = s.now.Add(time.Minute)
	if p := read[strangerBody](t, anna.want(200, "PUT", "/api/people/bob/squish", nil)); !p.Squished || p.SquishedYou {
		t.Errorf("after one squish: %+v", p)
	}
	anna.want(200, "PUT", "/api/people/bob/squish", nil)
	bob.hears("squish anna", "visit anna")
	if !bob.looks("anna").SquishedYou {
		t.Error("bob should see that anna squished him")
	}

	bob.want(200, "PUT", "/api/people/anna/squish", nil)
	anna.hears("match bob")
	if p := anna.looks("bob"); !p.Squished || !p.SquishedYou {
		t.Errorf("a match: %+v", p)
	}

	// Reading them clears the count. Nobody can clear someone else's.
	list := read[[]notificationBody](t, anna.want(200, "GET", "/api/notifications", nil))
	bob.want(200, "POST", "/api/notifications/read", anything{"ids": []int64{list[0].ID}})
	anna.hears("match bob")
	anna.want(200, "POST", "/api/notifications/read", anything{"ids": []int64{list[0].ID}})
	anna.hears()

	s.now = s.now.Add(time.Minute)
	bob.want(200, "DELETE", "/api/people/anna/squish", nil)
	anna.hears("unmatch bob")
	// Bob took his squish back, so anna can't notify him any more.
	before := bob.news()
	anna.want(200, "DELETE", "/api/people/bob/squish", nil)
	anna.want(200, "PUT", "/api/people/bob/squish", nil)
	anna.want(200, "POST", "/api/people/bob/visits", nil)
	bob.hears(before...)
	// Until he squishes her again.
	bob.want(200, "PUT", "/api/people/anna/squish", nil)
	s.now = s.now.Add(time.Minute)
	anna.want(200, "POST", "/api/people/bob/visits", nil)
	if got := bob.news(); got[0] != "visit anna" {
		t.Errorf("after squishing again: %v", got)
	}

	for list, want := range map[string]int{"squished-you": 1, "visited-you": 1, "you-squished": 1, "you-visited": 1, "you-blocked": 0} {
		if got := read[[]encounterBody](t, bob.want(200, "GET", "/api/encounters/"+list, nil)); len(got) != want {
			t.Errorf("%s: %d people, want %d", list, len(got), want)
		}
	}
	bob.want(404, "GET", "/api/encounters/users", nil)
}

func TestRefusedActions(t *testing.T) {
	s := newSite(t)
	anna, bob := s.person("anna", "woman", 1), s.pictured("bob", "man", 1)
	if e := readError(t, anna.want(403, "PUT", "/api/people/bob/squish", nil)); e.Code != "no_picture" {
		t.Errorf("without a picture: %+v", e)
	}
	for _, name := range []string{"nobody", "anna", "a%00b", "x%27--"} {
		anna.want(404, "POST", "/api/people/"+name+"/visits", nil)
		anna.want(404, "PUT", "/api/people/"+name+"/squish", nil)
	}
	s.member("newcomer")
	anna.want(404, "GET", "/api/people/newcomer", nil)
	s.browser().want(401, "GET", "/api/people/bob", nil)
	forged := *bob
	forged.csrf = ""
	forged.want(403, "PUT", "/api/people/anna/squish", nil)

	// A report is counted once and hides nobody.
	anna.want(200, "PUT", "/api/people/bob/report", nil)
	if p := read[strangerBody](t, anna.want(200, "PUT", "/api/people/bob/report", nil)); !p.Reported {
		t.Error("the report isn't shown")
	}
	if n := s.count(`SELECT count(*) FROM reports`); n != 1 {
		t.Errorf("%d reports", n)
	}
	bob.hears()

	body := anna.want(200, "GET", "/api/people/bob", nil).Body.String()
	for _, private := range []string{"@example.com", "41.89", "12.51", "2000-01-31", "atitude", "irth", "argon"} {
		if strings.Contains(body, private) {
			t.Errorf("the profile contains %q: %s", private, body)
		}
	}
}

func TestBlocking(t *testing.T) {
	s := newSite(t)
	anna, bob := s.pictured("anna", "woman", 1), s.pictured("bob", "man", 1)
	anna.want(200, "PUT", "/api/people/bob/squish", nil)
	bob.want(200, "PUT", "/api/people/anna/squish", nil)
	photo := anna.looks("bob").Photo
	annasPhoto := bob.looks("anna").Photo
	anna.want(200, "GET", "/api/photos/"+photo, nil)

	anna.want(204, "PUT", "/api/people/bob/block", nil)
	anna.hears()
	bob.hears()
	missing := bob.want(404, "GET", "/api/people/nobody", nil).Body.String()
	for _, b := range []struct {
		who   *browser
		other string
	}{{anna, "bob"}, {bob, "anna"}} {
		for _, call := range [][2]string{{"GET", ""}, {"POST", "/visits"}, {"PUT", "/squish"}, {"DELETE", "/squish"}, {"PUT", "/report"}} {
			if got := b.who.want(404, call[0], "/api/people/"+b.other+call[1], nil).Body.String(); got != missing {
				t.Errorf("a block must look like nobody: %s", got)
			}
		}
		if got := b.who.finds("/api/search"); len(got) != 0 {
			t.Errorf("the search still finds %v", got)
		}
		for _, list := range []string{"squished-you", "visited-you", "you-squished", "you-visited"} {
			if got := read[[]encounterBody](t, b.who.want(200, "GET", "/api/encounters/"+list, nil)); len(got) != 0 {
				t.Errorf("%s still shows %v", list, got)
			}
		}
	}
	anna.want(404, "GET", "/api/photos/"+photo, nil)
	bob.want(404, "GET", "/api/photos/"+annasPhoto, nil)
	if got := read[[]encounterBody](t, anna.want(200, "GET", "/api/encounters/you-blocked", nil)); len(got) != 1 || got[0].Username != "bob" {
		t.Errorf("blocked people: %v", got)
	}

	// Only the one who blocked can end it, and the squishes stay gone.
	bob.want(204, "DELETE", "/api/people/anna/block", nil)
	bob.want(404, "GET", "/api/people/anna", nil)
	anna.want(204, "DELETE", "/api/people/bob/block", nil)
	if p := anna.looks("bob"); p.Squished || p.SquishedYou {
		t.Errorf("after unblocking: %+v", p)
	}
}

// Two people who squish each other at the same moment must match, with one
// notification about it.
func TestSquishingAtTheSameTime(t *testing.T) {
	s := newSite(t)
	for i := range 5 {
		names := []string{"left" + string(rune('a'+i)), "right" + string(rune('a'+i))}
		people := []*browser{s.pictured(names[0], "woman", 1), s.pictured(names[1], "man", 1)}
		var both sync.WaitGroup
		for j, b := range people {
			both.Go(func() {
				if w := b.send("PUT", "/api/people/"+names[1-j]+"/squish", nil); w.Code != 200 {
					t.Errorf("%d %s", w.Code, w.Body)
				}
			})
		}
		both.Wait()
		news := append(people[0].news(), people[1].news()...)
		matches := 0
		for _, n := range news {
			if strings.HasPrefix(n, "match") {
				matches++
			}
		}
		if len(news) != 2 || matches != 1 {
			t.Errorf("news: %v", news)
		}
	}
}

// socket opens a page. The channel ends when the server closes it.
func (b *browser) socket(url string) <-chan eventBody {
	b.t.Helper()
	conn, res, err := websocket.Dial(context.Background(), url+"/api/live", &websocket.DialOptions{HTTPHeader: http.Header{
		"Origin": {b.origin}, "Cookie": {"__Host-matchy_session=" + b.cookie},
	}})
	if res != nil && res.Body != nil {
		defer func() { _ = res.Body.Close() }()
	}
	if err != nil {
		b.t.Fatalf("connecting: %v, %v", err, res)
	}
	b.t.Cleanup(func() { _ = conn.CloseNow() })
	events := make(chan eventBody, 100)
	go func() {
		defer close(events)
		for {
			_, data, err := conn.Read(context.Background())
			if err != nil {
				return
			}
			var e eventBody
			if json.Unmarshal(data, &e) == nil {
				events <- e
			}
		}
	}()
	return events
}

func next(t *testing.T, events <-chan eventBody, kind string) eventBody {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case e, open := <-events:
			if !open {
				if kind == "closed" {
					return e
				}
				t.Fatalf("the socket closed before %q", kind)
			}
			if string(e.Kind) == kind {
				return e
			}
		case <-timeout:
			t.Fatalf("no %q arrived", kind)
		}
	}
}

func TestLive(t *testing.T) {
	s := newSite(t)
	anna, bob := s.pictured("anna", "woman", 1), s.pictured("bob", "man", 1)
	web := httptest.NewServer(s.h)
	defer web.Close()

	events, second := bob.socket(web.URL), bob.socket(web.URL)
	p := anna.looks("bob")
	// The time is stored just after the socket opens, so it may take a moment.
	for range 100 {
		if p.LastSeen != nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
		p = anna.looks("bob")
	}
	if !p.Online || p.LastSeen == nil {
		t.Errorf("bob should be online: %+v", p)
	}
	if bob.looks("anna").Online {
		t.Error("anna has no page open")
	}
	anna.want(200, "PUT", "/api/people/bob/squish", nil)
	for _, page := range []<-chan eventBody{events, second} {
		if e := next(t, page, "notification"); e.Notification == nil || e.Notification.Kind != "squish" || e.Username != "anna" {
			t.Errorf("event: %+v", e)
		}
	}

	// Signing out in one browser closes its pages, and a new password all.
	other := s.browser()
	other.want(200, "POST", "/api/session", signInForm("bob", goodPassword))
	otherEvents := other.socket(web.URL)
	bob.want(204, "DELETE", "/api/session", nil)
	next(t, events, "closed")
	next(t, second, "closed")
	anna.want(200, "POST", "/api/people/bob/visits", nil)
	next(t, otherEvents, "notification")
	other.want(202, "POST", "/api/password/forgotten", form{"email": "bob@example.com"})
	other.want(204, "POST", "/api/password", form{"token": s.outbox.last(t, "reset"), "password": "seven green teapots"})
	next(t, otherEvents, "closed")
	if !anna.looks("bob").Online {
		t.Error("a short pause must not look like leaving")
	}

	dial := func(header http.Header) (*websocket.Conn, int, error) {
		conn, res, err := websocket.Dial(context.Background(), web.URL+"/api/live", &websocket.DialOptions{HTTPHeader: header})
		if res == nil {
			return conn, 0, err
		}
		if res.Body != nil {
			_ = res.Body.Close()
		}
		return conn, res.StatusCode, err
	}
	for name, header := range map[string]http.Header{
		"another site":             {"Origin": {"https://evil.example"}, "Cookie": {"__Host-matchy_session=" + anna.cookie}},
		"another site, signed out": {"Origin": {"https://evil.example"}},
	} {
		if _, status, err := dial(header); err == nil || status != 403 {
			t.Errorf("%s got in: %d", name, status)
		}
	}

	// Without a session the line closes at once, before any event. A 401 would
	// print an error in the browser.
	signedOut := anna.cookie
	anna.want(204, "DELETE", "/api/session", nil)
	for name, header := range map[string]http.Header{
		"nobody":            {"Origin": {testURL}},
		"an ended session":  {"Origin": {testURL}, "Cookie": {"__Host-matchy_session=" + signedOut}},
		"an invented token": {"Origin": {testURL}, "Cookie": {"__Host-matchy_session=invented"}},
	} {
		conn, _, err := dial(header)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, data, err := conn.Read(ctx)
		cancel()
		if websocket.CloseStatus(err) != 4401 {
			t.Errorf("%s got %q, %v", name, data, err)
		}
		_ = conn.CloseNow()
	}
}
