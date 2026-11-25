package world

import "sort"

func (__ractx *_ra7e101d0bCtx) _ra7e101d0bRange9() {
	__ractx._ra7e101d0bRangeValue10()
	for __ractx.v6 = range __ractx.t12 {
		if _ra7e101d0bRunLoop(2, func() {
			__ractx._ra7e101d0bLoop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bStep17() {
	__ractx.v8 = make([]string, 0, len(__ractx.v3))
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bRangeValue19() {
	__ractx.t13 = __ractx.v3
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bStep21() {
	__ractx.v8 = append(__ractx.v8, __ractx.v9)
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bLoop20() {
	__ractx._ra7e101d0bStep21()
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bRange18() {
	__ractx._ra7e101d0bRangeValue19()
	for __ractx.v9 = range __ractx.t13 {
		if _ra7e101d0bRunLoop(3, func() {
			__ractx._ra7e101d0bLoop20()
		}) {
			return
		}
	}
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bStep22() {
	sort.Strings(__ractx.v8)
}
func (__ractx *_ra7e101d0bCtx) execute() {
	__ractx._ra7e101d0bStep1()
	__ractx._ra7e101d0bRange2()
	__ractx._ra7e101d0bRange9()
	__ractx._ra7e101d0bStep17()
	__ractx._ra7e101d0bRange18()
	__ractx._ra7e101d0bStep22()
	{
		__ractx.t2 = __ractx.v8
		panic(_ra7e101d0bReturn)
	}
}

var _ra7e101d0bReturn = &struct{}{}

type _ra7e101d0bLoop struct {
	id        int
	breakLoop bool
}

func _ra7e101d0bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7e101d0bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7e101d0bReturn {
		panic(value)
	}
}
func _ra7e101d0bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7e101d0bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7e101d0bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7e101d0bLoop)
	if !_ra7e101d0bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7e101d0bLoopMatches(signal _ra7e101d0bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7e101d0bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
