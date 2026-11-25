package filesystem

import "reassay/bash"

func _ra31ae3622Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func shouldSkip(op bash.Op, ok bool) bool {
	switch op {
	case bash.OpAnd:
		return !ok
	case bash.OpOr:
		return ok
	}
	return false
}
