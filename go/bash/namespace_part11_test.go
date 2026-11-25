package bash

func (__ractx *_ra514dff6bCtx) _ra514dff6bIf9() {
	__ractx._ra514dff6bIfInit11()
	if __ractx._ra514dff6bCond10() {
		__ractx._ra514dff6bThen12()
	}
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bRangeValue15() {
	__ractx.t9 = []string{"cd /alice/other", "ls /alice/other"}
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bStep17() {
	_, _, _, __ractx.v7 = runNamespace(__ractx.v0, __ractx.v1, __ractx.v2, __ractx.v2.Path(), __ractx.v6)
	wantNotExist(__ractx.v0, __ractx.v7)
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bLoop16() {
	__ractx._ra514dff6bStep17()
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bRange14() {
	__ractx._ra514dff6bRangeValue15()
	for _, __ractx.v6 = range __ractx.t9 {
		if _ra514dff6bRunLoop(1, func() {
			__ractx._ra514dff6bLoop16()
		}) {
			return
		}
	}
}
func (__ractx *_ra514dff6bCtx) execute() {
	__ractx._ra514dff6bStep1()
	__ractx._ra514dff6bStep2()
	__ractx._ra514dff6bIf3()
	__ractx._ra514dff6bStep8()
	__ractx._ra514dff6bIf9()
	__ractx._ra514dff6bRange14()
}

var _ra514dff6bReturn = &struct{}{}

type _ra514dff6bLoop struct {
	id        int
	breakLoop bool
}

func _ra514dff6bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra514dff6bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra514dff6bReturn {
		panic(value)
	}
}
func _ra514dff6bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra514dff6bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra514dff6bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra514dff6bLoop)
	if !_ra514dff6bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra514dff6bLoopMatches(signal _ra514dff6bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra514dff6bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra514dff6bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
