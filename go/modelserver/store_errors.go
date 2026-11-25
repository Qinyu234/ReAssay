package modelserver

import (
	"errors"
	"strings"

	"modernc.org/sqlite"
	"reassay/store"
)

type storeErrorMatcher struct {
	kind  error
	match func(error) bool
}

var storeErrorMatchers = []storeErrorMatcher{
	{kind: errConflict, match: func(err error) bool { return errors.Is(err, store.ErrKilled) }},
	{kind: errNotFound, match: isMissingSession},
	{kind: errConflict, match: isUniqueStoreError},
}

func storeError(err error) error {
	if err == nil {
		return nil
	}
	kind := errInternal
	for _, matcher := range storeErrorMatchers {
		if matcher.match(err) {
			kind = matcher.kind
			break
		}
	}
	return &serviceError{kind: kind, message: err.Error(), cause: err}
}

func isMissingSession(err error) bool {
	return strings.HasPrefix(err.Error(), "no session named ")
}

func isUniqueStoreError(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	switch sqliteErr.Code() {
	case 1555, 2067:
		return true
	default:
		return false
	}
}
