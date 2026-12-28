package httpapi

import (
	"math"
	"net/http"
	"net/url"
	"strconv"

	"matchy/internal/domain"
	"matchy/internal/usecase"
)

// personBody is what lists show of someone else. Never add an email, a date of
// birth or coordinates.
type personBody struct {
	Username  string        `json:"username"`
	FirstName string        `json:"firstName"`
	Age       int           `json:"age"`
	Gender    domain.Gender `json:"gender"`
	Place     string        `json:"place"`
	// Km is null when one of the two has no location.
	Km          *int     `json:"km"`
	Fame        int      `json:"fame"`
	Photo       string   `json:"photo"`
	Tags        []string `json:"tags"`
	Common      []string `json:"common"`
	Squished    bool     `json:"squished"`
	SquishedYou bool     `json:"squishedYou"`
}

func newPersonBody(p domain.Person) personBody {
	body := personBody{
		Username: p.Username, FirstName: p.FirstName, Age: p.Age, Gender: p.Gender, Place: p.Place.Label(),
		Fame: p.Fame, Photo: p.PhotoID, Tags: p.Tags, Common: p.Common,
		Squished: p.Squished, SquishedYou: p.SquishedYou,
	}
	if p.Km >= 0 {
		km := int(math.Round(p.Km))
		body.Km = &km
	}
	return body
}

type foundBody struct {
	People []personBody `json:"people"`
	Total  int          `json:"total"`
	Near   *placeBody   `json:"near"`
}

func (s *server) sendFound(w http.ResponseWriter, found usecase.Found) {
	body := foundBody{People: make([]personBody, len(found.People)), Total: found.Total}
	for i, p := range found.People {
		body.People[i] = newPersonBody(p)
	}
	if found.Near != nil {
		body.Near = &placeBody{found.Near.ID, found.Near.Label()}
	}
	writeJSON(s.log, w, http.StatusOK, body)
}

// numbers reads optional whole numbers from an address.
type numbers struct {
	from     url.Values
	problems domain.Problems
}

func (n numbers) get(name string) *int {
	text := n.from.Get(name)
	if text == "" {
		return nil
	}
	v, err := strconv.Atoi(text)
	if err != nil {
		n.problems.Add(name, "Enter a whole number.")
		return nil
	}
	return &v
}

func readPeopleQuery(r *http.Request) (q domain.PeopleQuery, near *int, offset int, err error) {
	from := r.URL.Query()
	n := numbers{from, domain.Problems{}}
	q = domain.PeopleQuery{
		MinAge: n.get("minAge"), MaxAge: n.get("maxAge"), MinFame: n.get("minFame"), MaxFame: n.get("maxFame"),
		MaxKm: n.get("maxKm"), MinCommon: n.get("minCommon"),
		Tags: from["tag"], Sort: domain.Sort(from.Get("sort")), Reverse: from.Get("reverse") == "true",
	}
	near = n.get("near")
	if o := n.get("offset"); o != nil {
		offset = *o
	}
	return q, near, offset, n.problems.Err()
}

func (s *server) suggestions(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	q, _, offset, err := readPeopleQuery(r)
	if err != nil {
		return err
	}
	found, err := s.people.Suggest(r.Context(), a.ID, q, offset)
	if err != nil {
		return err
	}
	s.sendFound(w, found)
	return nil
}

type mapPoint struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// mappedBody is someone on the map. The point is domain.Candidate.OnMap, the
// only coordinates of others that ever leave the server.
type mappedBody struct {
	personBody
	mapPoint
}

type mapBody struct {
	Home   mapPoint     `json:"home"`
	People []mappedBody `json:"people"`
}

func (s *server) showMap(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	people, home, err := s.people.Map(r.Context(), a.ID)
	if err != nil {
		return err
	}
	body := mapBody{mapPoint(home.Point), make([]mappedBody, len(people))}
	for i, p := range people {
		body.People[i] = mappedBody{newPersonBody(p), mapPoint(p.OnMap())}
	}
	writeJSON(s.log, w, http.StatusOK, body)
	return nil
}

func (s *server) search(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	q, near, offset, err := readPeopleQuery(r)
	if err != nil {
		return err
	}
	found, err := s.people.Search(r.Context(), a.ID, q, near, offset)
	if err != nil {
		return err
	}
	s.sendFound(w, found)
	return nil
}
