// Package apperr defines domain error kinds and maps them to HTTP problems
// (RFC 9457). Features declare sentinel errors with New and return them (or
// wrap them); handlers convert with ToHuma.
package apperr

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// Kind classifies an error for the HTTP layer.
type Kind int

const (
	KindInternal Kind = iota
	KindInvalid
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
)

// Error is a domain error with a kind and a message safe to show to clients.
type Error struct {
	Kind Kind
	Msg  string
	Err  error
}

// New returns a sentinel error. Compare with errors.Is.
func New(k Kind, msg string) *Error { return &Error{Kind: k, Msg: msg} }

// Wrap attaches a kind and a client-safe message to err.
func Wrap(k Kind, msg string, err error) *Error { return &Error{Kind: k, Msg: msg, Err: err} }

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Msg + ": " + e.Err.Error()
	}
	return e.Msg
}

func (e *Error) Unwrap() error { return e.Err }

// Status returns the HTTP status for k.
func Status(k Kind) int {
	switch k {
	case KindInvalid:
		return http.StatusUnprocessableEntity
	case KindUnauthorized:
		return http.StatusUnauthorized
	case KindForbidden:
		return http.StatusForbidden
	case KindNotFound:
		return http.StatusNotFound
	case KindConflict:
		return http.StatusConflict
	}
	return http.StatusInternalServerError
}

const internalDetail = "internal server error"

// ToHuma converts err to a problem response. Errors without a known kind,
// or of KindInternal, are logged and answered with a generic 500.
func ToHuma(ctx context.Context, err error) huma.StatusError {
	if e, ok := errors.AsType[*Error](err); ok && e.Kind != KindInternal {
		return huma.NewError(Status(e.Kind), e.Msg)
	}
	slog.ErrorContext(ctx, "internal error", "error", err)
	return huma.NewError(http.StatusInternalServerError, internalDetail)
}
