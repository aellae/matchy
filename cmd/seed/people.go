package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"matchy/internal/adapter/postgres"
	"matchy/internal/domain"
)

const (
	population = 600
	// password opens every demo account. It is public: see the README.
	password = "two mochi one heart"
	// nearby is how far from the centre of a city its demo people live, in km.
	nearby = 40
)

// people invents the demo profiles. They are the same each time apart from the
// dates of birth, which follow the current date so that ages stay the same.
// Everything passes the checks that real people have to pass.
func people(count int, now time.Time, places []domain.Place, common func(string) bool) ([]domain.Profile, error) {
	rnd := rand.New(rand.NewPCG(42, 2024))
	homes, err := homesAround(places)
	if err != nil {
		return nil, err
	}
	shares := 0
	for _, h := range hubs {
		shares += h.share
	}

	used := map[string]bool{}
	// fresh asks for values until one is new.
	fresh := func(invent func() string) string {
		for {
			if v := invent(); !used[v] {
				used[v] = true
				return v
			}
		}
	}

	var all []domain.Profile
	for range count {
		gender := pickGender(rnd)
		var first, last string
		fresh(func() string {
			first, last = pick(rnd, namesFor(rnd, gender)), pick(rnd, lastNames)
			return first + " " + last
		})
		username := fresh(func() string {
			return fmt.Sprintf("%.10s_%s%d", asciiName(first), pick(rnd, usernameWords), 1+rnd.IntN(99))
		})

		age := min(domain.MinimumAge+int(rnd.ExpFloat64()*13), 80)
		born := now.AddDate(-age, 0, -1-rnd.IntN(360))
		account, err := domain.Registration{
			Username: username, Email: username + "@demo.example", FirstName: first, LastName: last,
			BirthDate: born.Format(time.DateOnly), Password: password,
		}.Check(now, common)
		if err != nil {
			return nil, fmt.Errorf("demo account %s: %w", username, err)
		}
		account.Confirmed = true

		var liked []interest
		bio := fresh(func() string {
			liked = nil
			for _, i := range rnd.Perm(len(interests))[:2+rnd.IntN(6)] {
				liked = append(liked, interests[i])
			}
			return strings.Join([]string{pick(rnd, openings), liked[0].line, liked[1].line, pick(rnd, closings)}, " ")
		})
		details := domain.Details{Gender: gender, Seeks: pickSeeks(rnd, gender), Bio: bio}
		for _, i := range liked {
			details.Tags = append(details.Tags, i.tag)
		}
		if details, err = details.Clean(); err != nil {
			return nil, fmt.Errorf("demo profile %s: %w", username, err)
		}

		n, city := rnd.IntN(shares), 0
		for ; n >= hubs[city].share; city++ {
			n -= hubs[city].share
		}
		home := pick(rnd, homes[city])

		p := domain.Profile{Account: account, Details: details, Location: &domain.Location{Place: home, Point: home.Point}}
		for i := range pickPhotoCount(rnd) {
			p.PhotoIDs = append(p.PhotoIDs, photoID(username, i))
		}
		all = append(all, p)
	}
	return all, nil
}

// photoID always gives the same picture the same id. A second run can then tell
// which files are missing.
func photoID(username string, n int) string {
	return uuid.NewSHA1(uuid.NameSpaceURL, fmt.Appendf(nil, "matchy-demo/%s/%d", username, n)).String()
}

// homesAround lists the places near each hub. The centre appears several times,
// because more people live there.
func homesAround(places []domain.Place) ([][]domain.Place, error) {
	byID := map[int]domain.Place{}
	for _, p := range places {
		byID[p.ID] = p
	}
	homes := make([][]domain.Place, len(hubs))
	for i, h := range hubs {
		centre, ok := byID[h.placeID]
		if !ok {
			return nil, errors.New("the list of places doesn't have every demo city")
		}
		for _, p := range places {
			if p.Population >= 5000 && domain.Kilometres(centre.Point, p.Point) <= nearby {
				homes[i] = append(homes[i], p)
			}
		}
		for range len(homes[i])/4 + 1 {
			homes[i] = append(homes[i], centre)
		}
	}
	return homes, nil
}

func pick[T any](rnd *rand.Rand, from []T) T { return from[rnd.IntN(len(from))] }

func pickGender(rnd *rand.Rand) domain.Gender {
	switch n := rnd.IntN(100); {
	case n < 45:
		return "woman"
	case n < 90:
		return "man"
	default:
		return "non-binary"
	}
}

func namesFor(rnd *rand.Rand, g domain.Gender) []string {
	switch {
	case g == "non-binary" || rnd.IntN(8) == 0:
		return anyNames
	case g == "woman":
		return womenNames
	default:
		return menNames
	}
}

// pickSeeks gives every orientation enough people to meet.
func pickSeeks(rnd *rand.Rand, g domain.Gender) []domain.Gender {
	n := rnd.IntN(100)
	if g == "non-binary" {
		switch {
		case n < 60:
			return nil
		case n < 80:
			return []domain.Gender{"woman", "non-binary"}
		default:
			return []domain.Gender{"man", "non-binary"}
		}
	}
	other := domain.Gender("man")
	if g == "man" {
		other = "woman"
	}
	switch {
	case n < 50:
		return []domain.Gender{other}
	case n < 68:
		return []domain.Gender{g}
	case n < 78:
		return []domain.Gender{"woman", "man"}
	default:
		return nil // Everyone.
	}
}

// pickPhotoCount leaves a few people without a picture, as in real life.
func pickPhotoCount(rnd *rand.Rand) int {
	switch n := rnd.IntN(100); {
	case n < 5:
		return 0
	case n < 50:
		return 1
	case n < 80:
		return 2
	case n < 95:
		return 3
	default:
		return domain.MaxPhotos
	}
}

// asciiName keeps the plain letters of a name, for a username.
func asciiName(name string) string {
	plain := []rune(domain.SearchForm(name))
	return string(slices.DeleteFunc(plain, func(r rune) bool { return r < 'a' || r > 'z' }))
}

// visits lets the demo people look at each other, so that fame differs and some
// of them match. They only visit people they could meet.
func visits(all []domain.Profile) []postgres.DemoVisit {
	rnd := rand.New(rand.NewPCG(7, 2024))
	charm := make([]float64, len(all))
	for i := range charm {
		charm[i] = 0.05 + 0.85*rnd.Float64()
	}
	var found []postgres.DemoVisit
	for i, from := range all {
		wanted := 10 + rnd.IntN(50)
		for _, j := range rnd.Perm(len(all)) {
			if wanted == 0 {
				break
			}
			if i == j || !from.Details.WouldMeet(all[j].Details) {
				continue
			}
			wanted--
			found = append(found, postgres.DemoVisit{
				From: from.Account.Username, To: all[j].Account.Username,
				// Nobody can squish without a picture.
				Squish: len(from.PhotoIDs) > 0 && rnd.Float64() < charm[j],
				Ago:    time.Duration(1+rnd.IntN(60*24*60)) * time.Minute,
			})
		}
	}
	return found
}
