package domain

import (
	"math"
	"testing"
)

func TestOnMap(t *testing.T) {
	for _, c := range []struct {
		name   string
		middle Point
		shift  Shift
	}{
		{"Florence", Point{43.77, 11.25}, Shift{2, -2}},
		{"no shift", Point{43.77, 11.25}, Shift{}},
		{"across the date line", Point{-17, 179.999}, Shift{0, 2}},
		{"far north", Point{78.2, 15.6}, Shift{-1, 2}},
	} {
		got := Candidate{Place: Place{Point: c.middle}, Shift: c.shift}.OnMap()
		want := math.Hypot(c.shift.NorthKm, c.shift.EastKm)
		if !got.Valid() || math.Abs(Kilometres(c.middle, got)-want) > 0.05 {
			t.Errorf("%s: %v is %.2f km away, want %.2f", c.name, got, Kilometres(c.middle, got), want)
		}
	}
}
