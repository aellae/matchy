package domain

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limits of a profile.
const (
	MaxPhotos = 5
	MaxTags   = 10
	MaxBio    = 500
)

// Gender is one of the genders in Genders.
type Gender string

// Genders lists every gender, for profiles and for who people want to meet.
var Genders = []Gender{"woman", "man", "non-binary"}

// Point is a position on Earth, in degrees.
type Point struct{ Latitude, Longitude float64 }

// Valid reports whether the point exists.
func (p Point) Valid() bool {
	// Written so that NaN, which is never within limits, is refused.
	return p.Latitude >= -90 && p.Latitude <= 90 && p.Longitude >= -180 && p.Longitude <= 180
}

// Coarse rounds to about 100 metres. That is enough for a neighbourhood, and
// what isn't stored can't leak.
func (p Point) Coarse() Point {
	round := func(v float64) float64 { return math.Round(v*1000) / 1000 }
	return Point{round(p.Latitude), round(p.Longitude)}
}

// Place is a city or a district of one.
type Place struct {
	ID                    int
	Name, Region, Country string
	Point                 Point
	Population            int
	District              bool
	SearchNames           []string
}

// Label is the name of the place with its surroundings.
func (p Place) Label() string {
	parts := []string{p.Name}
	for _, part := range []string{p.Region, p.Country} {
		if part != "" && part != parts[len(parts)-1] {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, ", ")
}

// Details is the part of a profile that people write themselves.
type Details struct {
	Gender Gender
	// Seeks holds the genders this person wants to meet. Empty means everyone.
	Seeks []Gender
	Bio   string
	Tags  []string
}

// Preferences is where the suggestions of a person start from. A nil limit is no
// limit. They are private and work in one direction only: they narrow this
// person's list, and never hide this person from others.
type Preferences struct{ MinAge, MaxAge, MaxKm *int }

// Check validates the preferences, with the same limits as any other list.
func (p Preferences) Check() error {
	_, err := PeopleQuery{MinAge: p.MinAge, MaxAge: p.MaxAge, MaxKm: p.MaxKm}.Clean()
	return err
}

// Location is where someone is, for matching.
type Location struct {
	Place Place
	Point Point
	// GPS is true when the position came from the device, with consent.
	GPS bool
}

// Profile is everything about one person. Only its owner may see all of it.
type Profile struct {
	Account     Account
	Details     Details
	Preferences Preferences
	Location    *Location
	// Mapped says that this person chose to appear on the map.
	Mapped bool
	// PhotoIDs starts with the profile picture.
	PhotoIDs []string
	// Squishers and Visitors count different people, for Fame.
	Squishers, Visitors int
}

// Missing lists what the profile still needs before its owner can meet people.
// A picture isn't on the list: without one you can look around, but not squish.
func (p Profile) Missing() []string {
	missing := []string{}
	for name, absent := range map[string]bool{
		"gender": p.Details.Gender == "", "bio": p.Details.Bio == "",
		"tags": len(p.Details.Tags) == 0, "location": p.Location == nil,
	} {
		if absent {
			missing = append(missing, name)
		}
	}
	slices.Sort(missing)
	return missing
}

var tagPattern = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{M}\p{N}_-]{1,29}$`)

// CleanTag brings a tag into its one stored form, so that #Vegan and vegan are
// the same. It returns "" for something that can't be a tag.
func CleanTag(tag string) string {
	tag = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(tag), "#"))
	if !utf8.ValidString(tag) || !tagPattern.MatchString(tag) {
		return ""
	}
	return tag
}

// Clean validates the details and brings them into the form that is stored.
func (d Details) Clean() (Details, error) {
	p := Problems{}
	if !slices.Contains(Genders, d.Gender) {
		p.Add("gender", "Choose one of these.")
	}
	seeks := []Gender{}
	for _, g := range Genders {
		if slices.Contains(d.Seeks, g) {
			seeks = append(seeks, g)
		}
	}
	for _, g := range d.Seeks {
		if !slices.Contains(Genders, g) {
			p.Add("seeks", "Choose from this list.")
		}
	}

	bio := cleanText(d.Bio)
	if bio == "" {
		p.Add("bio", "Write a few words about yourself.")
	} else if utf8.RuneCountInString(bio) > MaxBio {
		p.Add("bio", "Use at most 500 characters.")
	}

	tags := []string{}
	for _, t := range d.Tags {
		clean := CleanTag(t)
		if clean == "" {
			p.Add("tags", "Tags have 2 to 30 letters, numbers, dashes or underscores.")
		} else if !slices.Contains(tags, clean) {
			tags = append(tags, clean)
		}
	}
	if len(d.Tags) == 0 {
		p.Add("tags", "Add at least one interest.")
	} else if len(tags) > MaxTags {
		p.Add("tags", "Use at most 10 tags.")
	}
	return Details{Gender: d.Gender, Seeks: seeks, Bio: bio, Tags: tags}, p.Err()
}

// cleanText removes invisible control characters but keeps line breaks.
// PostgreSQL refuses null characters, and others can disguise text.
func cleanText(s string) string {
	s = strings.ReplaceAll(strings.ToValidUTF8(s, ""), "\r\n", "\n")
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if (unicode.IsControl(r) && r != '\n') || (r >= '\u202a' && r <= '\u202e') || (r >= '\u2066' && r <= '\u2069') {
			return -1
		}
		return r
	}, s))
}

// CheckNames validates and trims a first and last name.
func CheckNames(first, last string) (string, string, error) {
	first, last = strings.TrimSpace(first), strings.TrimSpace(last)
	p := Problems{}
	checkName(p, "firstName", first)
	checkName(p, "lastName", last)
	return first, last, p.Err()
}

// SearchForm simplifies text the way the search names of places are written.
// It returns "" for text that can't match anything.
func SearchForm(s string) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(plain(cleanText(s)), "’", "'")), " ")
	if utf8.RuneCountInString(s) < 2 || len(s) > 100 {
		return ""
	}
	return s
}

// Kilometres returns the distance between two points, along the surface.
func Kilometres(a, b Point) float64 {
	const radius = 6371
	rad := func(degrees float64) float64 { return degrees * math.Pi / 180 }
	dLat, dLon := rad(b.Latitude-a.Latitude), rad(b.Longitude-a.Longitude)
	h := math.Pow(math.Sin(dLat/2), 2) + math.Cos(rad(a.Latitude))*math.Cos(rad(b.Latitude))*math.Pow(math.Sin(dLon/2), 2)
	return 2 * radius * math.Asin(math.Sqrt(min(h, 1)))
}
