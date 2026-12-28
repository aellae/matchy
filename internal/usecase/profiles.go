package usecase

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"time"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// Profiles covers what people do with their own profile.
type Profiles struct {
	Store port.Profiles
	Files port.PhotoFiles
	Now   func() time.Time
	Log   *slog.Logger
}

// Get returns the complete profile, for its owner.
func (p *Profiles) Get(ctx context.Context, accountID string) (domain.Profile, error) {
	return p.Store.Get(ctx, accountID)
}

// SaveDetails validates and stores gender, preferences, biography and tags.
func (p *Profiles) SaveDetails(ctx context.Context, accountID string, details domain.Details) error {
	details, err := details.Clean()
	if err != nil {
		return err
	}
	return p.Store.SaveDetails(ctx, accountID, details)
}

// SavePreferences validates and stores where the suggestions start from.
func (p *Profiles) SavePreferences(ctx context.Context, accountID string, preferences domain.Preferences) error {
	if err := preferences.Check(); err != nil {
		return err
	}
	return p.Store.SavePreferences(ctx, accountID, preferences)
}

// UsePlace sets a location chosen by hand. It replaces a GPS position, which
// also withdraws the consent for it.
func (p *Profiles) UsePlace(ctx context.Context, accountID string, placeID int) error {
	place, err := p.Store.Place(ctx, placeID)
	if err != nil {
		return err
	}
	return p.Store.SaveLocation(ctx, accountID, domain.Location{Place: place, Point: place.Point}, nil)
}

// UsePosition sets a location from the device. Calling it is the consent: the
// client asks first, and the browser asks again.
func (p *Profiles) UsePosition(ctx context.Context, accountID string, point domain.Point) error {
	if !point.Valid() {
		return domain.NewError(domain.KindInvalid, "This position doesn't exist.")
	}
	point = point.Coarse()
	place, err := p.Store.NearestPlace(ctx, point)
	if err != nil {
		return err
	}
	now := p.Now()
	return p.Store.SaveLocation(ctx, accountID, domain.Location{Place: place, Point: point, GPS: true}, &now)
}

// ShowOnMap puts someone on the map, or takes them off.
func (p *Profiles) ShowOnMap(ctx context.Context, accountID string, shown bool) error {
	var consent *time.Time
	if shown {
		now := p.Now()
		consent = &now
	}
	saved, err := p.Store.SaveMapConsent(ctx, accountID, consent)
	if err == nil && !saved {
		return domain.NewError(domain.KindInvalid, "Tell us where you are first.")
	}
	return err
}

// RemoveLocation forgets where someone is.
func (p *Profiles) RemoveLocation(ctx context.Context, accountID string) error {
	return p.Store.RemoveLocation(ctx, accountID)
}

func tooManyPhotos() error {
	return domain.NewError(domain.KindConflict, "You already have 5 pictures. Remove one first.")
}

// AddPhoto stores an uploaded picture.
func (p *Profiles) AddPhoto(ctx context.Context, accountID string, upload io.Reader) error {
	// Checked first to spare the work, and again while storing, because several
	// uploads can arrive at once.
	profile, err := p.Store.Get(ctx, accountID)
	if err != nil {
		return err
	}
	if len(profile.PhotoIDs) >= domain.MaxPhotos {
		return tooManyPhotos()
	}
	id, err := p.Files.Save(upload)
	if err != nil {
		return err
	}
	if err := p.Store.AddPhoto(ctx, accountID, id); err != nil {
		p.removeFile(id)
		if errors.Is(err, port.ErrTooManyPhotos) {
			return tooManyPhotos()
		}
		return err
	}
	return nil
}

// RemovePhoto deletes one of the person's own pictures.
func (p *Profiles) RemovePhoto(ctx context.Context, accountID, photoID string) error {
	if err := p.Store.RemovePhoto(ctx, accountID, photoID); err != nil {
		return err
	}
	p.removeFile(photoID)
	return nil
}

// removeFile only logs a failure: nothing refers to the file any more.
func (p *Profiles) removeFile(id string) {
	if err := p.Files.Remove(id); err != nil {
		p.Log.Error("removing a picture", "id", id, "error", err)
	}
}

// SetMainPhoto chooses the profile picture.
func (p *Profiles) SetMainPhoto(ctx context.Context, accountID, photoID string) error {
	return p.Store.SetMainPhoto(ctx, accountID, photoID)
}

// OrderPhotos arranges the pictures. The first is the profile picture.
func (p *Profiles) OrderPhotos(ctx context.Context, accountID string, ids []string) error {
	err := p.Store.OrderPhotos(ctx, accountID, ids)
	if errors.Is(err, port.ErrOtherPhotos) {
		return domain.NewError(domain.KindConflict, "Your pictures have changed. Load the page again.")
	}
	return err
}

// EditPhoto replaces a picture with a changed copy. The copy has a new id, so
// no browser keeps showing the old one.
func (p *Profiles) EditPhoto(ctx context.Context, accountID, photoID string, edit domain.PhotoEdit) error {
	if err := edit.Check(); err != nil {
		return err
	}
	profile, err := p.Store.Get(ctx, accountID)
	if err != nil {
		return err
	}
	if !slices.Contains(profile.PhotoIDs, photoID) {
		return domain.NewError(domain.KindNotFound, "This picture does not exist.")
	}
	id, err := p.Files.Edit(photoID, edit)
	if err != nil {
		return err
	}
	if err := p.Store.ReplacePhoto(ctx, accountID, photoID, id); err != nil {
		p.removeFile(id)
		return err
	}
	p.removeFile(photoID)
	return nil
}

// OpenPhoto opens a picture for a signed-in viewer.
func (p *Profiles) OpenPhoto(ctx context.Context, viewerID, id string) (io.ReadSeekCloser, error) {
	ok, err := p.Store.MaySeePhoto(ctx, viewerID, id)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.NewError(domain.KindNotFound, "This picture does not exist.")
	}
	return p.Files.Open(id)
}

// SuggestTags returns popular tags that start with the given text.
func (p *Profiles) SuggestTags(ctx context.Context, text string) ([]string, error) {
	tag := domain.CleanTag(text + "xx") // Even one letter may be the start of a tag.
	if tag == "" {
		return []string{}, nil
	}
	return p.Store.SearchTags(ctx, tag[:len(tag)-2], 8)
}

// SearchPlaces returns the biggest places that start with the given text.
func (p *Profiles) SearchPlaces(ctx context.Context, text string) ([]domain.Place, error) {
	text = domain.SearchForm(text)
	if text == "" {
		return []domain.Place{}, nil
	}
	return p.Store.SearchPlaces(ctx, text, 8)
}
