package bash

import "fmt"

func (__ractx *_ra8797ec6cCtx) _ra8797ec6cThen4() {
	__ractx._ra8797ec6cIf5()
	{
		__ractx.t4, __ractx.t5 = "", noSuch(__ractx.v3)
		panic(_ra8797ec6cReturn)
	}
}
func (__ractx *_ra8797ec6cCtx) _ra8797ec6cIf2() {
	if __ractx._ra8797ec6cCond3() {
		__ractx._ra8797ec6cThen4()
	}
}
func (__ractx *_ra8797ec6cCtx) execute() {
	__ractx._ra8797ec6cStep1()
	__ractx._ra8797ec6cIf2()
	{
		__ractx.t4, __ractx.t5 = __ractx.v7, nil
		panic(_ra8797ec6cReturn)
	}
}

var _ra8797ec6cReturn = &struct{}{}

type _ra8797ec6cLoop struct {
	id        int
	breakLoop bool
}

func _ra8797ec6cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8797ec6cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8797ec6cReturn {
		panic(value)
	}
}
func _ra8797ec6cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8797ec6cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8797ec6cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8797ec6cLoop)
	if !_ra8797ec6cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8797ec6cLoopMatches(signal _ra8797ec6cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8797ec6cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8797ec6cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (m Mount) Glob(cwd, pattern string) (string, error) {
	layer, relative, ok := m.Locate(m.Resolve(cwd, pattern))
	if !ok || layer != LayerTree {
		return "", noSuch(pattern)
	}
	return relative, nil
}
func noSuch(shown string) error {
	if shown == "" {
		shown = "/"
	}
	return fmt.Errorf("%s: %w", shown, ErrNotExist)
}

type missingDirError struct{ path string }

func (e missingDirError) Error() string {
	return "cd: " + e.path + ": no such directory"
}
