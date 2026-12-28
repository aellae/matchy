package domain

import (
	"slices"
	"testing"
)

func TestWouldMeet(t *testing.T) {
	d := func(g Gender, seeks ...Gender) Details { return Details{Gender: g, Seeks: seeks} }
	for _, c := range []struct {
		name string
		a, b Details
		want bool
	}{
		{"a straight pair", d("woman", "man"), d("man", "woman"), true},
		{"he only seeks men", d("woman", "man"), d("man", "man"), false},
		{"two gay men", d("man", "man"), d("man", "man"), true},
		{"a straight woman and a woman", d("woman", "man"), d("woman"), false},
		{"no preference means everyone", d("woman"), d("woman"), true},
		{"no preference still needs the other to agree", d("woman"), d("man", "man"), false},
		{"bisexual and straight", d("man", "woman", "man"), d("woman", "man"), true},
		{"non-binary people are met when sought", d("non-binary"), d("woman", "man", "non-binary"), true},
		{"and not when they aren't", d("non-binary"), d("woman", "man"), false},
	} {
		if c.a.WouldMeet(c.b) != c.want || c.b.WouldMeet(c.a) != c.want {
			t.Errorf("%s: want %v in both directions", c.name, c.want)
		}
	}
}

func TestFame(t *testing.T) {
	for _, c := range []struct{ squishers, visitors, want int }{
		{0, 0, 20}, {1, 1, 27}, {0, 1, 18}, {50, 100, 47}, {100, 100, 93}, {0, 1000, 0}, {5000, 5000, 100},
	} {
		if got := Fame(c.squishers, c.visitors); got != c.want {
			t.Errorf("%d of %d: %d, want %d", c.squishers, c.visitors, got, c.want)
		}
	}
}

var (
	rome    = Point{41.9, 12.5}
	someone = Profile{Location: &Location{Point: rome}, Details: Details{Tags: []string{"tea", "cats", "jazz"}}}
)

func candidate(name string, north float64, age int, squishers, visitors int, tags ...string) Candidate {
	return Candidate{Username: name, BirthDate: today.AddDate(-age, 0, 0), Squishers: squishers, Visitors: visitors,
		Tags: tags, Place: Place{ID: 1, Point: Point{rome.Latitude + north/111.2, rome.Longitude}}}
}

func TestChoose(t *testing.T) {
	people := []Candidate{
		candidate("far_star", 300, 30, 90, 90, "tea", "cats", "jazz"),
		candidate("near_plain", 5, 40, 0, 10),
		candidate("near_common", 8, 25, 0, 10, "tea", "cats"),
		candidate("town", 40, 20, 50, 60, "tea", "cats", "jazz"),
	}
	n := func(v int) *int { return &v }
	for _, c := range []struct {
		name  string
		query PeopleQuery
		want  []string
	}{
		{"nearby first, then the best", PeopleQuery{}, []string{"near_common", "near_plain", "town", "far_star"}},
		{"by distance", PeopleQuery{Sort: SortDistance}, []string{"near_plain", "near_common", "town", "far_star"}},
		{"farthest first", PeopleQuery{Sort: SortDistance, Reverse: true}, []string{"far_star", "town", "near_common", "near_plain"}},
		{"by age", PeopleQuery{Sort: SortAge}, []string{"town", "near_common", "far_star", "near_plain"}},
		{"by fame", PeopleQuery{Sort: SortFame}, []string{"far_star", "town", "near_common", "near_plain"}},
		{"by common tags", PeopleQuery{Sort: SortTags}, []string{"town", "far_star", "near_common", "near_plain"}},
		{"ages include both ends", PeopleQuery{MinAge: n(25), MaxAge: n(30)}, []string{"near_common", "far_star"}},
		{"fame", PeopleQuery{MinFame: n(50)}, []string{"town", "far_star"}},
		{"low fame", PeopleQuery{MaxFame: n(50)}, []string{"near_common", "near_plain"}},
		{"distance", PeopleQuery{MaxKm: n(40)}, []string{"near_common", "near_plain", "town"}},
		{"common tags", PeopleQuery{MinCommon: n(3)}, []string{"town", "far_star"}},
		{"all the tags", PeopleQuery{Tags: []string{"#Jazz", "tea"}}, []string{"town", "far_star"}},
	} {
		q, err := c.query.Clean()
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		var got []string
		for _, p := range q.Choose(someone, nil, people, today) {
			got = append(got, p.Username)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}

	// From another place, the order changes and the distance shown doesn't.
	q, _ := PeopleQuery{MaxKm: n(10)}.Clean()
	found := q.Choose(someone, &people[0].Place.Point, people, today)
	if len(found) != 1 || found[0].Username != "far_star" || found[0].Km < 290 {
		t.Errorf("from another place: %+v", found)
	}
}

func TestPeopleQueryClean(t *testing.T) {
	n := func(v int) *int { return &v }
	for field, q := range map[string]PeopleQuery{
		"minAge": {MinAge: n(17)}, "maxAge": {MinAge: n(40), MaxAge: n(30)}, "maxFame": {MaxFame: n(101)},
		"maxKm": {MaxKm: n(0)}, "minCommon": {MinCommon: n(-1)}, "tags": {Tags: []string{"a b"}}, "sort": {Sort: "id; DROP TABLE users"},
	} {
		_, err := q.Clean()
		if e, ok := err.(*Error); !ok || e.Fields[field] == "" {
			t.Errorf("%s: %v", field, err)
		}
	}
}
