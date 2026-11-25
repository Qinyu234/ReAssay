package world

import "bytes"

func (__ractx *_ra72dd139Ctx) _ra72dd139Cond26() bool {
	return !bytes.Equal(__ractx.v6, __ractx.v2)
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Step28() {
	__ractx.v0.Fatalf("bytes changed after round trip: %d -> %d bytes", len(__ractx.v2), len(__ractx.v6))
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Then27() {
	__ractx._ra72dd139Step28()
}
func (__ractx *_ra72dd139Ctx) _ra72dd139If25() {
	if __ractx._ra72dd139Cond26() {
		__ractx._ra72dd139Then27()
	}
}
func (__ractx *_ra72dd139Ctx) execute() {
	__ractx._ra72dd139Step1()
	__ractx._ra72dd139Step2()
	__ractx._ra72dd139If3()
	__ractx._ra72dd139Step7()
	__ractx._ra72dd139If8()
	__ractx._ra72dd139If12()
	__ractx._ra72dd139If16()
	__ractx._ra72dd139Step20()
	__ractx._ra72dd139If21()
	__ractx._ra72dd139If25()
}

var _ra72dd139Return = &struct{}{}

type _ra72dd139Loop struct {
	id        int
	breakLoop bool
}

func _ra72dd139RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra72dd139RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra72dd139Return {
		panic(value)
	}
}
func _ra72dd139RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra72dd139RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra72dd139RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra72dd139Loop)
	if !_ra72dd139LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra72dd139LoopMatches(signal _ra72dd139Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra72dd139All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra72dd139Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
