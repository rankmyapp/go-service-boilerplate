package user

import "github.com/rankmyapp/go-service-boilerplate/internal/platform/apperr"

var (
	ErrNotFound   = apperr.New(apperr.KindNotFound, "user not found")
	ErrEmailTaken = apperr.New(apperr.KindConflict, "email already in use")
	ErrInvalidID  = apperr.New(apperr.KindInvalid, "invalid user id")
)
