package domain

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestDetailsAreCleaned(t *testing.T) {
	d, err := Details{Gender: "woman", Seeks: []Gender{"non-binary", "man", "man"},
		Bio: " Hi\r\nthere\x00\u202e ", Tags: []string{"#Vegan", "vegan ", "caffè"}}.Clean()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(d.Seeks, []Gender{"man", "non-binary"}) || d.Bio != "Hi\nthere" || !slices.Equal(d.Tags, []string{"vegan", "caffè"}) {
		t.Errorf("got %+v", d)
	}
}

func TestDetailsProblems(t *testing.T) {
	many := make([]string, 11)
	for i := range many {
		many[i] = "tag" + strings.Repeat("x", i)
	}
	good := Details{Gender: "man", Bio: "Hi", Tags: []string{"tea"}}
	for name, c := range map[string]struct {
		change func(*Details)
		field  string
	}{
		"no gender":      {func(d *Details) { d.Gender = "" }, "gender"},
		"unknown gender": {func(d *Details) { d.Gender = "cat" }, "gender"},
		"unknown seek":   {func(d *Details) { d.Seeks = []Gender{"cat"} }, "seeks"},
		"blank bio":      {func(d *Details) { d.Bio = " \n\x00" }, "bio"},
		"long bio":       {func(d *Details) { d.Bio = strings.Repeat("é", 501) }, "bio"},
		"no tags":        {func(d *Details) { d.Tags = nil }, "tags"},
		"markup tag":     {func(d *Details) { d.Tags = []string{"<b>"} }, "tags"},
		"short tag":      {func(d *Details) { d.Tags = []string{"#a"} }, "tags"},
		"many tags":      {func(d *Details) { d.Tags = many }, "tags"},
	} {
		d := good
		c.change(&d)
		_, err := d.Clean()
		var e *Error
		if !errors.As(err, &e) || len(e.Fields) != 1 || e.Fields[c.field] == "" {
			t.Errorf("%s: got %+v", name, e)
		}
	}
}

func TestPoints(t *testing.T) {
	for _, p := range []Point{{91, 0}, {0, -181}, {math.NaN(), 0}, {0, math.Inf(1)}} {
		if p.Valid() {
			t.Errorf("%v is not on Earth", p)
		}
	}
	if got := (Point{41.889512, 12.470388}).Coarse(); got != (Point{41.89, 12.47}) {
		t.Errorf("got %v", got)
	}
	rome, milan := Point{41.8919, 12.5113}, Point{45.4643, 9.1895}
	if km := Kilometres(rome, milan); km < 470 || km > 485 {
		t.Errorf("Rome to Milan is %f km", km)
	}
	if km := Kilometres(Point{0, 179.9}, Point{0, -179.9}); km > 25 {
		t.Errorf("across the date line: %f km", km)
	}
}

func TestSearchForm(t *testing.T) {
	for in, want := range map[string]string{" Forlì ": "forli", "L’Aquila": "l'aquila", "SAN  Lorenzo": "san lorenzo", "a": "", "\x00\x00": ""} {
		if got := SearchForm(in); got != want {
			t.Errorf("%q: got %q", in, got)
		}
	}
}
