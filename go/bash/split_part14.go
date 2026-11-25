package bash

import "strings"

func (__ractx *_raf4b76c84Ctx) _raf4b76c84Cond2() bool {
	return _raAny(func() bool {
		return __ractx.v0 >= '0' && __ractx.v0 <= '9'
	}, func() bool {
		return __ractx.v0 >=
			'a' && __ractx.v0 <= 'z'
	}, func() bool {
		return __ractx.v0 >= 'A' && __ractx.v0 <= 'Z'
	})
}
func (__ractx *_raf4b76c84Ctx) _raf4b76c84Then3() {
	{
		__ractx.t1 = true
		panic(_raf4b76c84Return)
	}
}
func (__ractx *_raf4b76c84Ctx) _raf4b76c84If1() {
	if __ractx._raf4b76c84Cond2() {
		__ractx._raf4b76c84Then3()
	}
}
func (__ractx *_raf4b76c84Ctx) execute() {
	__ractx._raf4b76c84If1()
	{
		__ractx.t1 = strings.ContainsRune("(_{#?@*!$-)", __ractx.v0)
		panic(_raf4b76c84Return)
	}
}

var _raf4b76c84Return = &struct{}{}

type _raf4b76c84Loop struct {
	id        int
	breakLoop bool
}

func _raf4b76c84RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf4b76c84RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf4b76c84Return {
		panic(value)
	}
}
func _raf4b76c84RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf4b76c84RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf4b76c84RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf4b76c84Loop)
	if !_raf4b76c84LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf4b76c84LoopMatches(signal _raf4b76c84Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf4b76c84All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf4b76c84Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
