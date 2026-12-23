// Package shared has the code used by both services.
package shared

import "errors"

// Common errors. The HTTP layer turns each one into a status code.
var (
	ErrInvalidInput = errors.New("invalid input")
	ErrUnauthorized = errors.New("unauthorized")
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("already exists")
)
