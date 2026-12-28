package httpapi

import (
	"fmt"
	"testing"
	"time"
)

func TestDates(t *testing.T) {
	s := newSite(t)
	anna, bob, eve := s.pictured("anna", "woman", 1), s.pictured("bob", "man", 1), s.pictured("eve", "woman", 1)
	day := s.now.AddDate(0, 0, 7).Format("2006-01-02")
	plan := anything{"place": "Caffè <b>Rivoire</b>", "at": day + "T19:30", "zone": "Europe/Rome"}
	list := func(b *browser) []dateBody {
		t.Helper()
		return read[[]dateBody](t, b.want(200, "GET", "/api/dates", nil))
	}
	s.squish("anna", "bob")
	anna.want(403, "POST", "/api/dates/bob", plan)
	s.squish("bob", "anna")
	if e := readError(t, anna.want(422, "POST", "/api/dates/bob", anything{"place": "", "at": "x", "zone": "Europe/Rome"})); e.Fields["place"] == "" || e.Fields["at"] == "" {
		t.Errorf("fields: %v", e.Fields)
	}
	made := read[[]dateBody](t, anna.want(200, "POST", "/api/dates/bob", plan))
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	if len(made) != 1 || !made[0].Mine || made[0].Username != "bob" || made[0].Status != "proposed" ||
		made[0].StartsAt.In(rome).Format("15:04") != "19:30" {
		t.Fatalf("anna sees %+v", made)
	}
	if n := bob.news(); n[0] != "date anna" {
		t.Errorf("bob's news: %v", n)
	}

	at := func(to string) string { return fmt.Sprintf("/api/dates/%s/%d", to, made[0].ID) }
	answer := func(b *browser, status int, to, what string, revision int) {
		t.Helper()
		b.want(status, "POST", at(to), anything{"status": what, "revision": revision})
	}
	answer(anna, 403, "bob", "accepted", 1)
	// Strangers get nowhere, not even with the right number.
	eve.want(403, "POST", at("bob"), anything{"status": "accepted", "revision": 1})
	if got := list(eve); len(got) != 0 {
		t.Errorf("eve sees %v", got)
	}
	s.squish("eve", "bob")
	s.squish("bob", "eve")
	answer(eve, 404, "bob", "accepted", 1)

	answer(bob, 200, "anna", "accepted", 1)
	if n := anna.news(); n[0] != "date-accepted bob" {
		t.Errorf("anna's news: %v", n)
	}
	// A new time needs a new yes, and the old one no longer counts.
	bob.want(200, "PUT", at("anna"), anything{"place": "Boboli", "at": day + "T18:00", "zone": "Europe/Rome", "revision": 1})
	if d := list(anna)[0]; d.Mine || d.Status != "proposed" || d.Place != "Boboli" || d.Revision != 2 {
		t.Errorf("after the change: %+v", d)
	}
	answer(anna, 409, "bob", "accepted", 1)
	answer(anna, 200, "bob", "accepted", 2)

	// Someone else's dates stay when a match ends.
	eve.want(200, "POST", "/api/dates/bob", plan)
	anna.want(200, "DELETE", "/api/people/bob/squish", nil)
	status := map[string]string{}
	for _, d := range list(bob) {
		status[d.Username] = string(d.Status)
	}
	if status["anna"] != "cancelled" || status["eve"] != "proposed" {
		t.Errorf("after the match: %v", status)
	}
	answer(bob, 403, "anna", "accepted", 2)

	eve.want(204, "PUT", "/api/people/bob/block", nil)
	if got := list(bob); len(got) != 1 {
		t.Errorf("bob sees dates with someone who blocked him: %+v", got)
	}
	if n := s.count(`SELECT count(*) FROM dates WHERE status = 'cancelled'`); n != 2 {
		t.Errorf("%d cancelled dates", n)
	}
	anna.want(404, "POST", "/api/dates/bob/99999999999999999999", anything{"status": "accepted", "revision": 1})
}
