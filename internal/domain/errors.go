package domain

import "errors"

var (
	ErrNotFound  = errors.New("railinspect: not found")
	ErrConflict  = errors.New("railinspect: conflict")
	ErrForbidden = errors.New("railinspect: forbidden")
	ErrInvalid   = errors.New("railinspect: invalid input")
	ErrExpired   = errors.New("railinspect: expired")
	ErrRevoked   = errors.New("railinspect: revoked")
	ErrCapacity  = errors.New("railinspect: capacity unavailable")
	ErrState     = errors.New("railinspect: invalid state transition")
)
