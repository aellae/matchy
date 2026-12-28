package domain

import (
	"strings"
	"testing"
	"time"
)

var dateNow = time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

func TestNewDate(t *testing.T) {
	for _, c := range []struct {
		name, place, at, zone, field string
	}{
		{"fine", "  Caffè\n Rivoire ", "2027-01-05T19:30", "Europe/Rome", ""},
		{"no place", " ", "2027-01-05T19:30", "Europe/Rome", "place"},
		{"null", "a\x00b", "2027-01-05T19:30", "Europe/Rome", "place"},
		{"long place", strings.Repeat("a", 121), "2027-01-05T19:30", "Europe/Rome", "place"},
		{"already 13:00 there", "Bar", "2026-12-28T12:59", "Europe/Rome", "at"},
		{"still to come there", "Bar", "2026-12-28T13:01", "Europe/Rome", ""},
		{"too far", "Bar", "2028-02-01T10:00", "Europe/Rome", "at"},
		{"skipped by summer time", "Bar", "2027-03-28T02:30", "Europe/Rome", "at"},
		{"no time", "Bar", "tomorrow", "Europe/Rome", "at"},
		{"the server's zone", "Bar", "2027-01-05T19:30", "Local", "zone"},
		{"no zone", "Bar", "2027-01-05T19:30", "", "zone"},
		{"a path", "Bar", "2027-01-05T19:30", "../../etc/passwd", "zone"},
	} {
		d, err := NewDate(c.place, c.at, c.zone, dateNow)
		if c.field == "" && err != nil || c.field != "" && !hasField(err, c.field) {
			t.Errorf("%s: %v", c.name, err)
		}
		if c.name == "fine" && (d.Place != "Caffè Rivoire" || !d.StartsAt.Equal(time.Date(2027, 1, 5, 18, 30, 0, 0, time.UTC))) {
			t.Errorf("%+v", d)
		}
	}
}

func hasField(err error, field string) bool {
	e, ok := err.(*Error) //nolint:errorlint // Never wrapped here.
	return ok && e.Fields[field] != ""
}

func TestAnsweringDates(t *testing.T) {
	later, earlier := dateNow.Add(time.Hour), dateNow.Add(-time.Hour)
	const fine = Kind(0)
	for _, c := range []struct {
		name     string
		date     Date
		match    bool
		revision int
		answer   DateStatus
		want     Kind
	}{
		{"yes", Date{StartsAt: later, Status: DateProposed}, true, 2, DateAccepted, fine},
		{"no", Date{StartsAt: later, Status: DateProposed}, true, 2, DateDeclined, fine},
		{"yes to myself", Date{Mine: true, StartsAt: later, Status: DateProposed}, true, 2, DateAccepted, KindForbidden},
		{"yes to an older version", Date{StartsAt: later, Status: DateProposed}, true, 1, DateAccepted, KindConflict},
		{"yes too late", Date{StartsAt: earlier, Status: DateProposed}, true, 2, DateAccepted, KindConflict},
		{"yes to a cancelled one", Date{StartsAt: later, Status: DateCancelled}, true, 2, DateAccepted, KindConflict},
		{"yes without a match", Date{StartsAt: later, Status: DateProposed}, false, 2, DateAccepted, KindForbidden},
		{"no after yes", Date{StartsAt: later, Status: DateAccepted}, true, 2, DateDeclined, KindForbidden},
		{"cancel after yes", Date{StartsAt: later, Status: DateAccepted}, true, 2, DateCancelled, fine},
		{"cancel my own", Date{Mine: true, StartsAt: later, Status: DateProposed}, true, 2, DateCancelled, fine},
		{"cancel what I was asked", Date{StartsAt: later, Status: DateProposed}, true, 2, DateCancelled, KindForbidden},
		{"nonsense", Date{StartsAt: later, Status: DateProposed}, true, 2, "maybe", KindNotFound},
	} {
		c.date.ID, c.date.Revision = 7, 2
		r := Relation{Squished: c.match, SquishedYou: true, Dates: []Date{c.date}}
		o, err := r.Answer(7, c.revision, c.answer, dateNow)
		if c.want == fine {
			if err != nil || o.Date == nil || o.Date.Status != c.answer || o.Notify == "" {
				t.Errorf("%s: %+v, %v", c.name, o, err)
			}
		} else if !IsKind(err, c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}

func TestMovingADateNeedsANewYes(t *testing.T) {
	d := Date{ID: 7, Place: "Bar", Zone: "UTC", StartsAt: dateNow.Add(time.Hour), Status: DateAccepted, Revision: 2}
	r := Relation{Squished: true, SquishedYou: true, Dates: []Date{d}}
	to := Date{Mine: true, Place: "Park", Zone: "UTC", StartsAt: d.StartsAt, Status: DateProposed, Revision: 1}
	o, err := r.Move(7, 2, to, dateNow)
	if err != nil || o.Date.Status != DateProposed || !o.Date.Mine || o.Date.Revision != 3 || o.Date.ID != 7 {
		t.Errorf("%+v, %v", o.Date, err)
	}
	to.Place = "Bar"
	if _, err := r.Move(7, 2, to, dateNow); !IsKind(err, KindInvalid) {
		t.Errorf("an unchanged date: %v", err)
	}
	r.Dates = []Date{d, d, d, d, d}
	if _, err := r.Propose(to, dateNow); !IsKind(err, KindConflict) {
		t.Errorf("a sixth date: %v", err)
	}
}

func TestDatesEndWithTheMatch(t *testing.T) {
	match := Relation{Squished: true, SquishedYou: true}
	if o, _ := match.Unsquish(); !o.EndDates {
		t.Error("unsquishing keeps the dates")
	}
	if o, _ := match.Block(); !o.EndDates {
		t.Error("blocking keeps the dates")
	}
}
