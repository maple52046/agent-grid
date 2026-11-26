// Package problem defines the categorized errors that use cases return, so
// every transport (HTTP, MCP, CLI) can report the same failure the same way.
package problem

import (
	"errors"
	"fmt"
)

// Kind is the category of a failure; transports map it to a status code.
type Kind string

// Failure categories.
const (
	KindInvalid         Kind = "invalid"
	KindUnauthenticated Kind = "unauthenticated"
	KindForbidden       Kind = "forbidden"
	KindNotFound        Kind = "not_found"
	KindConflict        Kind = "conflict"
	KindUnavailable     Kind = "unavailable"
	KindBusy            Kind = "busy"
	KindTooLarge        Kind = "too_large"
)

// Error is a failure with a category and a stable, machine-readable code
// (for example "agent_offline") that clients may branch on.
type Error struct {
	Kind    Kind
	Code    string
	Message string
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Message == "" {
		return e.Code
	}
	return e.Code + ": " + e.Message
}

// New returns an *Error with the given category, code, and message.
func New(kind Kind, code, format string, args ...any) error {
	return &Error{Kind: kind, Code: code, Message: fmt.Sprintf(format, args...)}
}

// As returns the *Error in err's chain, if any.
func As(err error) (*Error, bool) {
	var p *Error
	if errors.As(err, &p) {
		return p, true
	}
	return nil, false
}

// KindOf returns the category of err, or "" when err carries no *Error.
func KindOf(err error) Kind {
	if p, ok := As(err); ok {
		return p.Kind
	}
	return ""
}

// CodeOf returns the code of err, or "" when err carries no *Error.
func CodeOf(err error) string {
	if p, ok := As(err); ok {
		return p.Code
	}
	return ""
}

// NotFound reports a missing resource. Callers also use it for resources the
// caller may not see, so that existence is not disclosed.
func NotFound(what string) error {
	return New(KindNotFound, "not_found", "%s not found", what)
}

// Forbidden reports an action the caller may not perform.
func Forbidden(format string, args ...any) error {
	return New(KindForbidden, "forbidden", format, args...)
}

// Invalid reports a malformed request field.
func Invalid(code, format string, args ...any) error {
	return New(KindInvalid, code, format, args...)
}

// Unauthenticated reports missing, invalid, or revoked credentials.
func Unauthenticated(format string, args ...any) error {
	return New(KindUnauthenticated, "unauthenticated", format, args...)
}
