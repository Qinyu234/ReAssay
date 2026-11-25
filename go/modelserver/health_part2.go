package modelserver

import "net/http"

func (__ractx *_ra870355d3Ctx) _ra870355d3Step14() {
	writeJSON(__ractx.v1, http.StatusOK, map[string]any{"requests": __ractx.v5, "recent": __ractx.v3})
}
func (__ractx *_ra870355d3Ctx) execute() {
	__ractx._ra870355d3If1()
	__ractx._ra870355d3Step4()
	__ractx._ra870355d3If5()
	__ractx._ra870355d3Step9()
	__ractx._ra870355d3If10()
	__ractx._ra870355d3Step14()
}

var _ra870355d3Return = &struct{}{}

type _ra870355d3Loop struct {
	id        int
	breakLoop bool
}

func _ra870355d3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra870355d3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra870355d3Return {
		panic(value)
	}
}
func _ra870355d3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra870355d3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra870355d3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra870355d3Loop)
	if !_ra870355d3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra870355d3LoopMatches(signal _ra870355d3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra870355d3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra870355d3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
