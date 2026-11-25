package persona

import (
	"errors"
	"regexp"
)

const DefaultPath = ".reassay/personas.json"

const storageVersion = 1

var (
	ErrNotFound = errors.New("persona: not found")
	ErrConflict = errors.New("persona: revision conflict")
	ErrInvalid  = errors.New("persona: invalid content")
)

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)
