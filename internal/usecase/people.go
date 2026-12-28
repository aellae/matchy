package usecase

import (
	"context"
	"slices"
	"time"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// People covers finding others.
type People struct {
	Store    port.People
	Profiles port.Profiles
	News     port.Notifications
	Live     port.Live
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

// Map lists everyone who fits and chose to appear on the map, and the place the
// viewer is at.
func (p *People) Map(ctx context.Context, accountID string) ([]domain.Person, domain.Place, error) {
	viewer, err := p.viewer(ctx, accountID)
	if err != nil {
		return nil, domain.Place{}, err
	}
	home, err := p.Profiles.Place(ctx, viewer.Location.Place.ID)
	if err != nil {
		return nil, home, err
	}
	candidates, err := p.Store.Candidates(ctx, accountID, true)
	if err != nil {
		return nil, home, err
	}
	candidates = slices.DeleteFunc(candidates, func(c domain.Candidate) bool { return !c.Mapped })
	everyone, err := domain.PeopleQuery{}.Clean()
	if err != nil {
		return nil, home, err
	}
	return everyone.Choose(viewer, nil, candidates, p.Now()), home, nil
}

// Seen is a whole profile, seen from where the viewer stands.
type Seen struct {
	Person domain.Person
	domain.Stranger
}

const encounterLimit = 200

// Look returns someone's profile without counting as a visit.
func (p *People) Look(ctx context.Context, viewerID, username string) (Seen, bool, error) {
	var seen Seen
	viewer, err := p.viewer(ctx, viewerID)
	if err != nil {
		return seen, false, err
	}
	if !domain.ValidUsername(username) {
		return seen, false, domain.ErrNoPerson
	}
	stranger, err := p.Store.Look(ctx, viewerID, username)
	if err != nil {
		return seen, false, err
	}
	if err := stranger.Relation.MayMeet(); err != nil {
		return seen, false, err
	}
	return Seen{stranger.See(viewer, p.Now()), stranger}, p.Live.Online(stranger.ID), nil
}

// act stores what someone does to another person and tells the open pages of
// both, once it is stored.
func (p *People) act(ctx context.Context, actor domain.Account, username string, decide port.Decide) (port.Acted, error) {
	if !domain.ValidUsername(username) {
		return port.Acted{}, domain.ErrNoPerson
	}
	changed, ended := false, false
	done, err := p.Store.Act(ctx, actor.ID, username, p.Now(), func(r domain.Relation) (domain.Outcome, error) {
		o, err := decide(r)
		changed = o.Squish || o.Unsquish || o.Block || o.Date != nil
		ended = r.Match() && (o.Unsquish || o.Block)
		return o, err
	})
	if err != nil {
		return done, err
	}
	if m := done.Message; m != nil {
		theirs := *m
		theirs.Mine = false
		p.Live.Send(done.OtherID, port.Event{Kind: port.EventMessage, Username: actor.Username, Message: &theirs})
		// The writer may have the chat open in another tab.
		p.Live.Send(actor.ID, port.Event{Kind: port.EventMessage, Username: username, Message: m})
	}
	if n := done.Notification; n != nil {
		p.Live.Send(done.OtherID, port.Event{Kind: port.EventNotification, Username: n.Username, Notification: n})
	}
	if changed {
		// A call can't outlive the match. The pages also hear it from here, so
		// that it doesn't depend on what the other browser does.
		end := &domain.Signal{Kind: domain.SignalEnd}
		if ended {
			p.Live.Send(done.OtherID, port.Event{Kind: port.EventCall, Username: actor.Username, Signal: end})
			p.Live.Send(actor.ID, port.Event{Kind: port.EventCall, Username: username, Signal: end})
		}
		p.Live.Send(done.OtherID, port.Event{Kind: port.EventChanged, Username: actor.Username})
		p.Live.Send(actor.ID, port.Event{Kind: port.EventChanged, Username: username})
	}
	return done, nil
}

// match returns the id of someone this person may talk to.
func (p *People) match(ctx context.Context, accountID, username string) (string, error) {
	if !domain.ValidUsername(username) {
		return "", domain.ErrNoPerson
	}
	other, err := p.Store.Look(ctx, accountID, username)
	if err != nil {
		return "", err
	}
	return other.ID, other.Relation.MayTalk()
}

// Visit records a look at someone's profile.
func (p *People) Visit(ctx context.Context, actor domain.Account, username string) error {
	if _, err := p.viewer(ctx, actor.ID); err != nil {
		return err
	}
	_, err := p.act(ctx, actor, username, domain.Relation.Visit)
	return err
}

// Squish likes someone. If they already did the same, it is a match.
func (p *People) Squish(ctx context.Context, actor domain.Account, username string) error {
	viewer, err := p.viewer(ctx, actor.ID)
	if err != nil {
		return err
	}
	_, err = p.act(ctx, actor, username, func(r domain.Relation) (domain.Outcome, error) {
		return r.Squish(len(viewer.PhotoIDs) > 0)
	})
	return err
}

// Unsquish takes a squish back and ends a match.
func (p *People) Unsquish(ctx context.Context, actor domain.Account, username string) error {
	_, err := p.act(ctx, actor, username, domain.Relation.Unsquish)
	return err
}

// Block separates two people completely.
func (p *People) Block(ctx context.Context, actor domain.Account, username string) error {
	_, err := p.act(ctx, actor, username, domain.Relation.Block)
	return err
}

// Unblock ends a block that the actor made.
func (p *People) Unblock(ctx context.Context, actor domain.Account, username string) error {
	_, err := p.act(ctx, actor, username, domain.Relation.Unblock)
	return err
}

// Report records that an account looks fake.
func (p *People) Report(ctx context.Context, actor domain.Account, username string) error {
	_, err := p.act(ctx, actor, username, domain.Relation.Report)
	return err
}

// Met is someone from a list of encounters.
type Met struct {
	domain.Person
	At time.Time
}

// Encounters lists who visited or squished whom, newest first.
func (p *People) Encounters(ctx context.Context, accountID string, kind domain.EncounterKind) ([]Met, error) {
	viewer, err := p.Profiles.Get(ctx, accountID)
	if err != nil {
		return nil, err
	}
	found, err := p.Store.Encounters(ctx, accountID, kind, encounterLimit)
	if err != nil {
		return nil, err
	}
	met := make([]Met, len(found))
	for i, e := range found {
		met[i] = Met{e.See(viewer, p.Now()), e.At}
	}
	return met, nil
}

// MarkRead marks notifications of this person as seen.
func (p *People) MarkRead(ctx context.Context, accountID string, ids []int64) error {
	if err := p.News.MarkRead(ctx, accountID, ids, p.Now()); err != nil {
		return err
	}
	// Other tabs show the count too.
	p.Live.Send(accountID, port.Event{Kind: port.EventChanged})
	return nil
}
