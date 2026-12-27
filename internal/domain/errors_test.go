package domain

import (
	"errors"
	"fmt"
	"testing"
)

func TestIsKindSeesThroughWrapping(t *testing.T) {
	err := fmt.Errorf("loading profile: %w", NewError(KindNotFound, "No such profile."))
	if !IsKind(err, KindNotFound) {
		t.Error("a wrapped not-found error should be recognised")
	}
	if IsKind(err, KindConflict) || IsKind(errors.New("boom"), KindNotFound) {
		t.Error("other errors must not match")
	}
}

func TestProblems(t *testing.T) {
	p := Problems{}
	// Returning a typed nil here would make every valid form fail.
	if err := p.Err(); err != nil {
		t.Fatalf("no problems should mean no error, got %v", err)
	}
	p.Add("email", "first")
	p.Add("email", "second")
	var e *Error
	if !errors.As(p.Err(), &e) || e.Kind != KindInvalid || e.Fields["email"] != "first" {
		t.Errorf("unexpected error: %+v", e)
	}
}
