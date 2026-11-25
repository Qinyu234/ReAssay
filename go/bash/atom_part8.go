package bash

import "strings"

func (__ractx *_ra6bc44249Ctx) _ra6bc44249Cond11() bool {
	return __ractx.v0.state != nil
}
func (__ractx *_ra6bc44249Ctx) _ra6bc44249Step13() {
	__ractx.v0.state.lastExit, __ractx.v0.state.lastErr = __ractx.v1, __ractx.v2
}
func (__ractx *_ra6bc44249Ctx) _ra6bc44249Then12() {
	__ractx._ra6bc44249Step13()
}
func (__ractx *_ra6bc44249Ctx) _ra6bc44249If10() {
	if __ractx._ra6bc44249Cond11() {
		__ractx._ra6bc44249Then12()
	}
}
func (__ractx *_ra6bc44249Ctx) execute() {
	__ractx._ra6bc44249If1()
	__ractx._ra6bc44249If10()
}

var _ra6bc44249Return = &struct{}{}

type _ra6bc44249Loop struct {
	id        int
	breakLoop bool
}

func _ra6bc44249RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6bc44249RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6bc44249Return {
		panic(value)
	}
}
func _ra6bc44249RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6bc44249RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6bc44249RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6bc44249Loop)
	if !_ra6bc44249LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6bc44249LoopMatches(signal _ra6bc44249Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6bc44249All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6bc44249Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func appendLine(text, extra string) string {
	if text == "" {
		return extra
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + extra
}
