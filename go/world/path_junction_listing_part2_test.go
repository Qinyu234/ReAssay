package world

import "strings"

func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22If14() {
	if __ractx._ra8ab2f22Cond15() {
		__ractx._ra8ab2f22Then16()
	}
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22RangeValue19() {
	__ractx.t9 = __ractx.v5
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Cond22() bool {
	return strings.Contains(__ractx.v6, "link")
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Step24() {
	__ractx.v0.Fatalf("junction leaked into ListDir: %v", __ractx.v5)
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Then23() {
	__ractx._ra8ab2f22Step24()
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22If21() {
	if __ractx._ra8ab2f22Cond22() {
		__ractx._ra8ab2f22Then23()
	}
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Loop20() {
	__ractx._ra8ab2f22If21()
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Range18() {
	__ractx._ra8ab2f22RangeValue19()
	for _, __ractx.v6 = range __ractx.t9 {
		if _ra8ab2f22RunLoop(2, func() {
			__ractx._ra8ab2f22Loop20()
		}) {
			return
		}
	}
}
func (__ractx *_ra8ab2f22Ctx) execute() {
	__ractx._ra8ab2f22Step1()
	__ractx._ra8ab2f22If2()
	__ractx._ra8ab2f22Range6()
	__ractx._ra8ab2f22Step13()
	__ractx._ra8ab2f22If14()
	__ractx._ra8ab2f22Range18()
}

var _ra8ab2f22Return = &struct{}{}

type _ra8ab2f22Loop struct {
	id        int
	breakLoop bool
}

func _ra8ab2f22RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8ab2f22RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8ab2f22Return {
		panic(value)
	}
}
func _ra8ab2f22RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8ab2f22RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8ab2f22RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8ab2f22Loop)
	if !_ra8ab2f22LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8ab2f22LoopMatches(signal _ra8ab2f22Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8ab2f22All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
