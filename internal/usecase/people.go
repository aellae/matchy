package usecase

import (
	"context"
	"time"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// People covers finding others.
type People struct {
	Store    port.People
	Profiles port.Profiles
	Now      func() time.Time
}

// PageSize is how many people one page of a list holds.
const PageSize = 24

// Found is one page of a list of people.
type Found struct {
	People []domain.Person
	Total  int
	// Near is the place the search started from, or nil.
	Near *domain.Place
}

// viewer returns the profile of someone who is about to look at others.
func (p *People) viewer(ctx context.Context, accountID string) (domain.Profile, error) {
	profile, err := p.Profiles.Get(ctx, accountID)
	if err == nil && len(profile.Missing()) > 0 {
		err = &domain.Error{Kind: domain.KindForbidden, Code: "incomplete_profile",
			Message: "Complete your profile first, so that others can see who you are."}
	}
	return profile, err
}

// Suggest lists people who fit, without those already squished.
func (p *People) Suggest(ctx context.Context, accountID string, q domain.PeopleQuery, offset int) (Found, error) {
	return p.find(ctx, accountID, q, nil, offset, false)
}

// Search lists everyone who fits. With a place, distances count from there.
func (p *People) Search(ctx context.Context, accountID string, q domain.PeopleQuery, placeID *int, offset int) (Found, error) {
	return p.find(ctx, accountID, q, placeID, offset, true)
}

func (p *People) find(ctx context.Context, accountID string, q domain.PeopleQuery, placeID *int, offset int, withSquished bool) (Found, error) {
	var found Found
	q, err := q.Clean()
	if err != nil {
		return found, err
	}
	viewer, err := p.viewer(ctx, accountID)
	if err != nil {
		return found, err
	}
	var origin *domain.Point
	if placeID != nil {
		place, err := p.Profiles.Place(ctx, *placeID)
		if err != nil {
			return found, err
		}
		found.Near, origin = &place, &place.Point
	}
	candidates, err := p.Store.Candidates(ctx, accountID, withSquished)
	if err != nil {
		return found, err
	}
	all := q.Choose(viewer, origin, candidates, p.Now())
	start := min(max(offset, 0), len(all))
	found.Total, found.People = len(all), all[start:min(start+PageSize, len(all))]
	return found, nil
}
