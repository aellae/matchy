package domain

import "math"

// Shift moves someone on the map by a distance that is theirs for good.
type Shift struct{ NorthKm, EastKm float64 }

const kmPerDegree = 111.2

// OnMap is where the map shows someone. It starts from the middle of their
// place, which is public, and never from their position: a person who chose a
// place by hand would give their shift away, and with it any position they
// share later.
func (c Candidate) OnMap() Point {
	middle := c.Place.Point
	// Near the poles a degree of longitude is almost nothing.
	across := kmPerDegree * max(math.Cos(middle.Latitude*math.Pi/180), 0.05)
	return Point{
		Latitude:  min(max(middle.Latitude+c.Shift.NorthKm/kmPerDegree, -90), 90),
		Longitude: math.Remainder(middle.Longitude+c.Shift.EastKm/across, 360),
	}
}
