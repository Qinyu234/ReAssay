package store

import "path/filepath"

func (__ractx *_rade12cdf0Ctx) _rade12cdf0Step16() {
	__ractx.v6 = filepath.Dir(__ractx.v0)
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0Cond18() bool {
	return __ractx.v6 == __ractx.v0
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0Then19() {
	{
		__ractx.t1 = __ractx.v4
		panic(_rade12cdf0Return)
	}
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0If17() {
	if __ractx._rade12cdf0Cond18() {
		__ractx._rade12cdf0Then19()
	}
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0Step20() {
	__ractx.v0 = __ractx.v6
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0Loop11() {
	__ractx._rade12cdf0If12()
	__ractx._rade12cdf0Step16()
	__ractx._rade12cdf0If17()
	__ractx._rade12cdf0Step20()
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0For10() {
	for {
		if _rade12cdf0RunLoop(1, func() {
			__ractx._rade12cdf0Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_rade12cdf0Ctx) execute() {
	__ractx._rade12cdf0If1()
	__ractx._rade12cdf0Step9()
	__ractx._rade12cdf0For10()
}

var _rade12cdf0Return = &struct{}{}

type _rade12cdf0Loop struct {
	id        int
	breakLoop bool
}

func _rade12cdf0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rade12cdf0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rade12cdf0Return {
		panic(value)
	}
}
func _rade12cdf0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rade12cdf0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rade12cdf0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rade12cdf0Loop)
	if !_rade12cdf0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rade12cdf0LoopMatches(signal _rade12cdf0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rade12cdf0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
