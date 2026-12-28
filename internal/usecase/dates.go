package usecase

import (
	"context"
	"time"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// Dates covers planning to meet a match.
type Dates struct {
	Store  port.Dates
	People *People
}

// dateMemory is how long past dates stay on the list.
const dateMemory = 30 * 24 * time.Hour

// List returns the dates of this person, the earliest first.
func (d *Dates) List(ctx context.Context, accountID string) ([]domain.Plan, error) {
	return d.Store.List(ctx, accountID, d.People.Now().Add(-dateMemory))
}

// Propose asks a match out.
func (d *Dates) Propose(ctx context.Context, actor domain.Account, username, place, at, zone string) error {
	now := d.People.Now()
	date, err := domain.NewDate(place, at, zone, now)
	if err != nil {
		return err
	}
	_, err = d.People.act(ctx, actor, username, func(r domain.Relation) (domain.Outcome, error) { return r.Propose(date, now) })
	return err
}

// Move proposes another place or time for a date.
func (d *Dates) Move(ctx context.Context, actor domain.Account, username string, id int64, revision int, place, at, zone string) error {
	now := d.People.Now()
	to, err := domain.NewDate(place, at, zone, now)
	if err != nil {
		return err
	}
	_, err = d.People.act(ctx, actor, username, func(r domain.Relation) (domain.Outcome, error) { return r.Move(id, revision, to, now) })
	return err
}

// Answer accepts, declines or cancels a date.
func (d *Dates) Answer(ctx context.Context, actor domain.Account, username string, id int64, revision int, answer domain.DateStatus) error {
	_, err := d.People.act(ctx, actor, username, func(r domain.Relation) (domain.Outcome, error) {
		return r.Answer(id, revision, answer, d.People.Now())
	})
	return err
}
