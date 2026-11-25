package world

import "path/filepath"

func _ra8edf0d5cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8edf0d5cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8edf0d5cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8edf0d5cLoop)
	if !_ra8edf0d5cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8edf0d5cLoopMatches(signal _ra8edf0d5cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8edf0d5cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8edf0d5cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *objectStore) blobPath(digest string) string {
	return filepath.Join(s.root, "blobs", digest[:2], digest[2:])
}
