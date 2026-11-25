package configuration

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound = errors.New("configuration: not found")
	ErrConflict = errors.New("configuration: revision conflict")
	ErrInvalid  = errors.New("configuration: invalid configuration")
)

type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("configuration: invalid %s: %s", e.Field, e.Reason)
}

func (e *ValidationError) Unwrap() error {
	return ErrInvalid
}
