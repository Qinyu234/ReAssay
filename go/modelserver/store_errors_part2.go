package modelserver

import (
	"errors"
	"strings"

	"modernc.org/sqlite"
)

type _ra2b44cc25Loop struct {
	id        int
	breakLoop bool
}

func _ra2b44cc25RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2b44cc25RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2b44cc25Return {
		panic(value)
	}
}
func _ra2b44cc25RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2b44cc25RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2b44cc25RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2b44cc25Loop)
	if !_ra2b44cc25LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2b44cc25LoopMatches(signal _ra2b44cc25Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2b44cc25All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2b44cc25Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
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
