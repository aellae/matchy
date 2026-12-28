package domain

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// DateStatus says how far a date is.
type DateStatus string

// A date is proposed until the other person answers.
const (
	DateProposed  DateStatus = "proposed"
	DateAccepted  DateStatus = "accepted"
	DateDeclined  DateStatus = "declined"
	DateCancelled DateStatus = "cancelled"
)

// Date is a plan of two matches to meet.
type Date struct {
	ID int64
	// Mine says that the viewer made the latest proposal.
	Mine     bool
	Place    string
	StartsAt time.Time
	// Zone is the time zone of the place, such as Europe/Rome.
	Zone   string
	Status DateStatus
	// Revision grows with every change of place or time.
	Revision int
}

// Plan is a date with the person it is with.
type Plan struct {
	Date
	Username, FirstName, PhotoID string
}

const (
	maxDatePlace = 120
	maxOpenDates = 5
	dateHorizon  = 366 * 24 * time.Hour
)

// open reports whether something can still happen to the date.
func (d Date) open(now time.Time) bool {
	return (d.Status == DateProposed || d.Status == DateAccepted) && d.StartsAt.After(now)
}

// NewDate checks a proposal. at is what the clock at the place shows, as
// 2027-01-31T19:30.
func NewDate(place, at, zone string, now time.Time) (Date, error) {
	d := Date{Mine: true, Place: strings.Join(strings.Fields(place), " "), Zone: zone, Status: DateProposed, Revision: 1}
	p := Problems{}
	if n := utf8.RuneCountInString(d.Place); n == 0 || n > maxDatePlace || !utf8.ValidString(d.Place) || strings.ContainsFunc(d.Place, unicode.IsControl) {
		p.Add("place", "Say where to meet, in up to 120 characters.")
	}
	// Go takes "" and "Local" for the zone of the server.
	location, err := time.LoadLocation(zone)
	if err != nil || zone == "" || zone == "Local" {
		p.Add("zone", "Choose a time zone from the list.")
		return d, p.Err()
	}
	const layout = "2006-01-02T15:04"
	start, err := time.ParseInLocation(layout, at, location)
	switch {
	case err != nil:
		p.Add("at", "Choose a day and a time.")
	case start.Format(layout) != at:
		p.Add("at", "This time doesn't exist there: the clocks go forward that night.")
	case !start.After(now):
		p.Add("at", "Choose a time that is still to come.")
	case start.After(now.Add(dateHorizon)):
		p.Add("at", "Choose a day within a year.")
	}
	d.StartsAt = start.UTC()
	return d, p.Err()
}

// find returns a date that can still change, as long as it is the one the actor
// has seen.
func (r Relation) find(id int64, revision int, now time.Time) (Date, error) {
	if err := r.MayTalk(); err != nil {
		return Date{}, err
	}
	i := slices.IndexFunc(r.Dates, func(d Date) bool { return d.ID == id })
	if i < 0 {
		return Date{}, NewError(KindNotFound, "We can't find this date.")
	}
	d := r.Dates[i]
	if !d.open(now) || d.Revision != revision {
		return d, NewError(KindConflict, "This date has changed in the meantime. Look at it again.")
	}
	return d, nil
}

// Propose asks the other person out.
func (r Relation) Propose(d Date, now time.Time) (Outcome, error) {
	if err := r.MayTalk(); err != nil {
		return Outcome{}, err
	}
	waiting := 0
	for _, old := range r.Dates {
		if old.open(now) {
			waiting++
		}
	}
	if waiting >= maxOpenDates {
		return Outcome{}, NewError(KindConflict, "You two already have %d dates planned. Start with those.", maxOpenDates)
	}
	return Outcome{Date: &d, Notify: r.notify(NotifyDate)}, nil
}

// Move changes the place or time. Whatever was agreed no longer counts: the
// other person has to say yes again.
func (r Relation) Move(id int64, revision int, to Date, now time.Time) (Outcome, error) {
	d, err := r.find(id, revision, now)
	if err != nil {
		return Outcome{}, err
	}
	if d.Place == to.Place && d.StartsAt.Equal(to.StartsAt) && d.Zone == to.Zone {
		return Outcome{}, NewError(KindInvalid, "Nothing has changed yet.")
	}
	to.ID, to.Revision = d.ID, d.Revision+1
	return Outcome{Date: &to, Notify: r.notify(NotifyDateChanged)}, nil
}

// Answer accepts, declines or cancels a date. Only the one who was asked can
// accept or decline.
func (r Relation) Answer(id int64, revision int, answer DateStatus, now time.Time) (Outcome, error) {
	d, err := r.find(id, revision, now)
	if err != nil {
		return Outcome{}, err
	}
	kind := NotifyDateCancelled
	switch answer {
	case DateAccepted, DateDeclined:
		if d.Mine || d.Status != DateProposed {
			return Outcome{}, NewError(KindForbidden, "Only the person who was asked can answer.")
		}
		kind = NotifyDateAccepted
		if answer == DateDeclined {
			kind = NotifyDateDeclined
		}
	case DateCancelled:
		if !d.Mine && d.Status == DateProposed {
			return Outcome{}, NewError(KindForbidden, "You can decline this date, but not cancel it.")
		}
	default:
		return Outcome{}, NewError(KindNotFound, "There is no such answer.")
	}
	d.Status = answer
	return Outcome{Date: &d, Notify: r.notify(kind)}, nil
}
