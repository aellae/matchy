package domain

import (
	"cmp"
	"math"
	"slices"
	"time"
)

// WouldMeet reports whether two people fit what the other is looking for. It
// works both ways: her wish to meet him isn't enough if he only seeks men.
func (d Details) WouldMeet(other Details) bool {
	open := func(seeks []Gender, g Gender) bool { return len(seeks) == 0 || slices.Contains(seeks, g) }
	return open(d.Seeks, other.Gender) && open(other.Seeks, d.Gender)
}

// Fame is the public rating from 0 to 100: the share of visitors who also
// squished. The added numbers start everyone at 20 and keep a single visit from
// deciding everything.
func Fame(squishers, visitors int) int {
	return min(100, int(math.Round(100*float64(squishers+2)/float64(visitors+10))))
}

// Candidate is a stored person as others may see them in a list.
type Candidate struct {
	ID, Username, FirstName string
	BirthDate               time.Time
	Gender                  Gender
	// Place is public. The exact point isn't part of a candidate, and distances
	// are measured to the middle of the place: otherwise somebody could search
	// from many places and work out where a person lives.
	Place Place
	// PhotoID is the profile picture, or "".
	PhotoID             string
	Tags                []string
	Squishers, Visitors int
	// Squished says that the viewer squished them, SquishedYou the opposite.
	Squished, SquishedYou bool
	// Mapped says that they chose to appear on the map.
	Mapped bool
	Shift  Shift
}

// Person is a candidate seen from where the viewer stands.
type Person struct {
	Candidate
	Age, Fame int
	// Km is the distance from the viewer, or -1 when one of them has no location.
	Km float64
	// Common holds the tags that both have.
	Common []string

	fromOrigin float64
}

// Score says how well someone fits, from 0 to 1.
func Score(km float64, common, fame int) float64 {
	return 0.4/(1+km/25) + 0.4*float64(min(common, 5))/5 + 0.2*float64(fame)/100
}

// zone groups distances, so that people nearby always come first.
func zone(km float64) int {
	for i, limit := range []float64{10, 50, 100} {
		if km <= limit {
			return i
		}
	}
	return 3
}

// Sort is an order for a list of people.
type Sort string

// The orders people can choose from. Each starts at its most useful end.
const (
	SortBest     Sort = "best"
	SortDistance Sort = "distance"
	SortAge      Sort = "age"
	SortFame     Sort = "fame"
	SortTags     Sort = "tags"
)

var orders = map[Sort]func(a, b Person) int{
	SortBest: func(a, b Person) int {
		return cmp.Or(cmp.Compare(zone(a.fromOrigin), zone(b.fromOrigin)),
			cmp.Compare(Score(b.fromOrigin, len(b.Common), b.Fame), Score(a.fromOrigin, len(a.Common), a.Fame)))
	},
	SortDistance: func(a, b Person) int { return cmp.Compare(a.fromOrigin, b.fromOrigin) },
	SortAge:      func(a, b Person) int { return cmp.Compare(a.Age, b.Age) },
	SortFame:     func(a, b Person) int { return cmp.Compare(b.Fame, a.Fame) },
	SortTags:     func(a, b Person) int { return cmp.Compare(len(b.Common), len(a.Common)) },
}

// PeopleQuery is what someone asks for in a list of people. A nil limit is no
// limit.
type PeopleQuery struct {
	MinAge, MaxAge, MinFame, MaxFame, MaxKm, MinCommon *int
	// Tags must all be present.
	Tags    []string
	Sort    Sort
	Reverse bool
}

// Clean validates the query.
func (q PeopleQuery) Clean() (PeopleQuery, error) {
	p := Problems{}
	within := func(field string, v *int, low, high int) {
		if v != nil && (*v < low || *v > high) {
			p.Add(field, NewError(KindInvalid, "Choose a number from %d to %d.", low, high).Message)
		}
	}
	within("minAge", q.MinAge, MinimumAge, 120)
	within("maxAge", q.MaxAge, MinimumAge, 120)
	within("minFame", q.MinFame, 0, 100)
	within("maxFame", q.MaxFame, 0, 100)
	within("maxKm", q.MaxKm, 1, 20000)
	within("minCommon", q.MinCommon, 0, MaxTags)
	if q.MinAge != nil && q.MaxAge != nil && *q.MinAge > *q.MaxAge {
		p.Add("maxAge", "This is lower than the youngest age.")
	}
	if q.MinFame != nil && q.MaxFame != nil && *q.MinFame > *q.MaxFame {
		p.Add("maxFame", "This is lower than the lowest fame.")
	}
	tags := []string{}
	for _, t := range q.Tags {
		clean := CleanTag(t)
		if clean == "" {
			p.Add("tags", "Tags have 2 to 30 letters, numbers, dashes or underscores.")
		} else if !slices.Contains(tags, clean) {
			tags = append(tags, clean)
		}
	}
	if len(tags) > MaxTags {
		p.Add("tags", "Use at most 10 tags.")
	}
	q.Tags = tags
	if q.Sort == "" {
		q.Sort = SortBest
	}
	if orders[q.Sort] == nil {
		p.Add("sort", "Choose an order from the list.")
	}
	return q, p.Err()
}

func (q PeopleQuery) accepts(p Person) bool {
	atLeast := func(limit *int, v int) bool { return limit == nil || v >= *limit }
	atMost := func(limit *int, v int) bool { return limit == nil || v <= *limit }
	for _, t := range q.Tags {
		if !slices.Contains(p.Tags, t) {
			return false
		}
	}
	return atLeast(q.MinAge, p.Age) && atMost(q.MaxAge, p.Age) &&
		atLeast(q.MinFame, p.Fame) && atMost(q.MaxFame, p.Fame) &&
		atMost(q.MaxKm, int(math.Round(p.fromOrigin))) && atLeast(q.MinCommon, len(p.Common))
}

// See works out what the viewer sees of a candidate.
func (c Candidate) See(viewer Profile, now time.Time) Person {
	p := Person{Candidate: c, Age: Age(c.BirthDate, now), Fame: Fame(c.Squishers, c.Visitors), Km: -1, Common: []string{}}
	if viewer.Location != nil && c.Place.ID != 0 {
		p.Km = Kilometres(viewer.Location.Point, c.Place.Point)
	}
	p.fromOrigin = p.Km
	for _, t := range c.Tags {
		if slices.Contains(viewer.Details.Tags, t) {
			p.Common = append(p.Common, t)
		}
	}
	return p
}

// Choose filters and orders candidates for a viewer. Distances for filters and
// order count from origin if there is one, and otherwise from the viewer.
func (q PeopleQuery) Choose(viewer Profile, origin *Point, candidates []Candidate, now time.Time) []Person {
	chosen := []Person{}
	for _, c := range candidates {
		p := c.See(viewer, now)
		if origin != nil {
			p.fromOrigin = Kilometres(*origin, c.Place.Point)
		}
		if q.accepts(p) {
			chosen = append(chosen, p)
		}
	}
	order := orders[q.Sort]
	slices.SortFunc(chosen, func(a, b Person) int {
		by := order(a, b)
		if q.Reverse {
			by = -by
		}
		// Equal people still need a fixed order, or pages would overlap.
		return cmp.Or(by, orders[SortBest](a, b), cmp.Compare(a.Username, b.Username))
	})
	return chosen
}

// Stranger is a whole profile as others may see it: everything but the email
// address, the date of birth and the exact position.
type Stranger struct {
	Candidate
	LastName string
	Bio      string
	Seeks    []Gender
	PhotoIDs []string
	Relation Relation
	// LastSeen is empty for someone who never came by.
	LastSeen *time.Time
}

// EncounterKind is a list of people somebody has had to do with.
type EncounterKind string

// The lists of the activity page, and the people someone blocked.
const (
	SquishedMe EncounterKind = "squished-you"
	VisitedMe  EncounterKind = "visited-you"
	ISquished  EncounterKind = "you-squished"
	IVisited   EncounterKind = "you-visited"
	IBlocked   EncounterKind = "you-blocked"
)

// Encounter is one entry of such a list.
type Encounter struct {
	Candidate
	At time.Time
}

// Unread counts what someone hasn't seen yet.
type Unread struct{ Notifications, Messages int }
