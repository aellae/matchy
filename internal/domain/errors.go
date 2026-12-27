// Package domain holds the types and pure rules of Matchy. It knows nothing
// about HTTP or SQL.
package domain

import (
	"errors"
	"fmt"
)

// Kind says what went wrong, in terms every adapter can translate. The HTTP
// adapter maps each kind to one status code.
type Kind int

// The zero Kind is deliberately not a valid one.
const (
	KindInvalid Kind = iota + 1
	KindUnauthenticated
	KindForbidden
	KindNotFound
	KindConflict
	KindTooLarge
	KindRateLimited
)

// Error is an expected failure: its message is safe to show to the user. Any
// other error type is unexpected, gets logged, and is shown only as a generic
// message.
type Error struct {
	Kind    Kind
	Message string
	// Code tells the client about one special case. Usually empty: the kind is
	// enough.
	Code string
	// Fields holds one message per invalid form field.
	Fields map[string]string
}

func (e *Error) Error() string { return e.Message }

// NewError builds an expected failure.
func NewError(kind Kind, format string, args ...any) *Error {
	return &Error{Kind: kind, Message: fmt.Sprintf(format, args...)}
}

// IsKind reports whether err is, or wraps, an expected failure of this kind.
func IsKind(err error, kind Kind) bool {
	var e *Error
	return errors.As(err, &e) && e.Kind == kind
}

// Problems collects invalid fields, so that a form shows all of its mistakes at
// once instead of one per attempt.
type Problems map[string]string

// Add records a problem. The first one for each field wins.
func (p Problems) Add(field, message string) {
	if _, exists := p[field]; !exists {
		p[field] = message
	}
}

// Err returns nil when there are no problems.
func (p Problems) Err() error {
	if len(p) == 0 {
		return nil
	}
	return &Error{Kind: KindInvalid, Message: "Some fields need another look.", Fields: p}
}
