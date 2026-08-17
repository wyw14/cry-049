package domain

import "errors"

var (
	ErrNotFound             = errors.New("not found")
	ErrAlreadyExists        = errors.New("already exists")
	ErrInvalidArgument      = errors.New("invalid argument")
	ErrPermissionDenied     = errors.New("permission denied")
	ErrUnauthorized         = errors.New("unauthorized")
	ErrConflict             = errors.New("conflict")
	ErrPreconditionFailed   = errors.New("precondition failed")
	ErrUnsupported          = errors.New("unsupported operation")
	ErrDuplicateAsset       = errors.New("duplicate asset hash")
	ErrMissingSource        = errors.New("missing source")
	ErrExpiredAuthorization = errors.New("expired authorization")
	ErrInvalidTransition    = errors.New("invalid state transition")
	ErrUnconfirmedSource    = errors.New("unconfirmed source")
)
