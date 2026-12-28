package domain

import "testing"

func TestRelation(t *testing.T) {
	squish := func(r Relation) (Outcome, error) { return r.Squish(true) }
	for _, c := range []struct {
		name string
		do   func(Relation) (Outcome, error)
		with Relation
		want Outcome
		code string // Of the refusal, or "gone" for a 404.
	}{
		{"a first look", Relation.Visit, Relation{}, Outcome{Visit: true, Notify: NotifyVisit}, ""},
		{"a look at someone who unsquished me", Relation.Visit, Relation{Muted: true}, Outcome{Visit: true}, ""},
		{"a look past a block", Relation.Visit, Relation{Blocked: true}, Outcome{}, "gone"},
		{"a squish", squish, Relation{}, Outcome{Squish: true, FirstVisit: true, Notify: NotifySquish}, ""},
		{"a squish back", squish, Relation{SquishedYou: true}, Outcome{Squish: true, FirstVisit: true, Notify: NotifyMatch}, ""},
		{"a squish for someone who muted me", squish, Relation{Muted: true}, Outcome{Squish: true, FirstVisit: true}, ""},
		{"a second squish", squish, Relation{Squished: true}, Outcome{}, ""},
		{"a squish without a picture", func(r Relation) (Outcome, error) { return r.Squish(false) }, Relation{}, Outcome{}, "no_picture"},
		{"a squish past a block", squish, Relation{Blocked: true}, Outcome{}, "gone"},
		{"taking a squish back", Relation.Unsquish, Relation{Squished: true}, Outcome{Unsquish: true}, ""},
		{"ending a match", Relation.Unsquish, Relation{Squished: true, SquishedYou: true}, Outcome{Unsquish: true, EndDates: true, Notify: NotifyUnmatch}, ""},
		{"nothing to take back", Relation.Unsquish, Relation{SquishedYou: true}, Outcome{}, ""},
		{"a block tells nobody", Relation.Block, Relation{Squished: true, SquishedYou: true}, Outcome{Block: true, EndDates: true}, ""},
		{"a report", Relation.Report, Relation{}, Outcome{Report: true}, ""},
		{"a second report", Relation.Report, Relation{Reported: true}, Outcome{}, ""},
	} {
		got, err := c.do(c.with)
		if c.code != "" {
			e, ok := err.(*Error)
			if !ok || (c.code == "gone") != (e == ErrNoPerson) || (c.code != "gone" && e.Code != c.code) {
				t.Errorf("%s: %v", c.name, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: %+v, error %v", c.name, got, err)
		}
	}
	for _, c := range []struct {
		with Relation
		want bool
	}{
		{Relation{Squished: true, SquishedYou: true}, true}, {Relation{Squished: true}, false}, {Relation{SquishedYou: true}, false},
		{Relation{Squished: true, SquishedYou: true, Blocked: true}, false},
	} {
		if (c.with.MayTalk() == nil) != c.want {
			t.Errorf("talking with %+v: want %v", c.with, c.want)
		}
	}
}
