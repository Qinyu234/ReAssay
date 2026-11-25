package bash

func (__ractx *_rad051808bCtx) _rad051808bRange3() {
	__ractx._rad051808bRangeValue4()
	for _, __ractx.v3 = range __ractx.t7 {
		if _rad051808bRunLoop(1, func() {
			__ractx._rad051808bLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_rad051808bCtx) _rad051808bCond8() bool {
	return len(__ractx.v5) != 1 || __ractx.v5[0] != "a.txt"
}
func (__ractx *_rad051808bCtx) _rad051808bIfInit9() {
	__ractx.v5, _ = __ractx.v1.List()
}
func (__ractx *_rad051808bCtx) _rad051808bStep11() {
	__ractx.v0.Fatalf("world changed: %v", __ractx.v5)
}
func (__ractx *_rad051808bCtx) _rad051808bThen10() {
	__ractx._rad051808bStep11()
}
func (__ractx *_rad051808bCtx) _rad051808bIf7() {
	__ractx._rad051808bIfInit9()
	if __ractx._rad051808bCond8() {
		__ractx._rad051808bThen10()
	}
}
func (__ractx *_rad051808bCtx) execute() {
	__ractx._rad051808bStep1()
	__ractx._rad051808bStep2()
	__ractx._rad051808bRange3()
	__ractx._rad051808bIf7()
}

var _rad051808bReturn = &struct{}{}

type _rad051808bLoop struct {
	id        int
	breakLoop bool
}

func _rad051808bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad051808bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad051808bReturn {
		panic(value)
	}
}
func _rad051808bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad051808bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad051808bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad051808bLoop)
	if !_rad051808bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad051808bLoopMatches(signal _rad051808bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad051808bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad051808bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
