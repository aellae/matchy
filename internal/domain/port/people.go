package port

import (
	"context"

	"matchy/internal/domain"
)

// People finds other people for a viewer.
type People interface {
	// Candidates returns everyone the viewer may meet: a complete profile, a fit
	// in both directions, and no block between them. People the viewer already
	// squished are only included when asked for.
	Candidates(ctx context.Context, viewerID string, withSquished bool) ([]domain.Candidate, error)
}
