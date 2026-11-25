package modelserver

import (
	"errors"
	"fmt"
	"reassay/store"
)

func _ra8cb80cddAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8cb80cddAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func sessionSendError(err error) error {
	if errors.Is(err, store.ErrKilled) {
		return fail(errConflict, "session has already been killed")
	}
	return fmt.Errorf("session send: %w", err)
}
