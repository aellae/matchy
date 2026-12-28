package port

import (
	"context"
	"errors"
	"io"
	"time"

	"matchy/internal/domain"
)

// ErrTooManyPhotos means that a profile already has all the pictures it can.
var ErrTooManyPhotos = errors.New("too many photos")

// ErrOtherPhotos means that the pictures changed in the meantime.
var ErrOtherPhotos = errors.New("other photos")

// Profiles stores profiles. Lookups that find nothing return a domain error of
// kind not found.
type Profiles interface {
	Get(ctx context.Context, accountID string) (domain.Profile, error)
	SaveDetails(ctx context.Context, accountID string, details domain.Details) error
	SavePreferences(ctx context.Context, accountID string, preferences domain.Preferences) error
	// SaveLocation stores a location. consent is nil unless it came from GPS.
	SaveLocation(ctx context.Context, accountID string, location domain.Location, consent *time.Time) error
	// RemoveLocation also takes the person off the map.
	RemoveLocation(ctx context.Context, accountID string) error
	// SaveMapConsent puts someone on the map, or takes them off with nil. It
	// returns false for someone without a location.
	SaveMapConsent(ctx context.Context, accountID string, consent *time.Time) (bool, error)

	AddPhoto(ctx context.Context, accountID, photoID string) error
	RemovePhoto(ctx context.Context, accountID, photoID string) error
	// SetMainPhoto makes a picture of this account its profile picture.
	SetMainPhoto(ctx context.Context, accountID, photoID string) error

	// OrderPhotos puts the pictures in this order. It returns ErrOtherPhotos
	// unless the ids are exactly those of the profile.
	OrderPhotos(ctx context.Context, accountID string, ids []string) error
	// ReplacePhoto puts another picture in the place of one.
	ReplacePhoto(ctx context.Context, accountID, oldID, newID string) error
	// MaySeePhoto reports whether the picture exists and there is no block
	// between its owner and the viewer.
	MaySeePhoto(ctx context.Context, viewerID, photoID string) (bool, error)

	// SearchTags returns the most used tags that start with prefix.
	SearchTags(ctx context.Context, prefix string, limit int) ([]string, error)
	SearchPlaces(ctx context.Context, prefix string, limit int) ([]domain.Place, error)
	Place(ctx context.Context, id int) (domain.Place, error)
	NearestPlace(ctx context.Context, point domain.Point) (domain.Place, error)
}

// PhotoFiles stores the pictures themselves.
type PhotoFiles interface {
	// Save checks an upload, converts it and returns its new id. An upload that
	// isn't an acceptable picture gives a domain error.
	Save(upload io.Reader) (string, error)
	// Edit saves a changed copy and returns its id.
	Edit(id string, edit domain.PhotoEdit) (string, error)
	Open(id string) (io.ReadSeekCloser, error)
	Remove(id string) error
}
