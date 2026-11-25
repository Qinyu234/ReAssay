package bash

import (
	"path/filepath"
	"strings"
)

func (__ractx *_ra68bea1dbCtx) _ra68bea1dbCond7() bool {
	return strings.HasPrefix(__ractx.v3, "-")
}
func (__ractx *_ra68bea1dbCtx) _ra68bea1dbCond10() bool {
	return effectFlagsWithValue[__ractx.v3]
}
func (__ractx *_ra68bea1dbCtx) _ra68bea1dbStep12() {
	__ractx.v2++
}
func (__ractx *_ra68bea1dbCtx) _ra68bea1dbThen11() {
	__ractx._ra68bea1dbStep12()
}
func (__ractx *_ra68bea1dbCtx) _ra68bea1dbIf9() {
	if __ractx._ra68bea1dbCond10() {
		__ractx._ra68bea1dbThen11()
	}
}
func (__ractx *_ra68bea1dbCtx) _ra68bea1dbThen8() {
	__ractx._ra68bea1dbIf9()
	panic(_ra68bea1dbLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra68bea1dbCtx) _ra68bea1dbIf6() {
	if __ractx._ra68bea1dbCond7() {
		__ractx._ra68bea1dbThen8()
	}
}
func (__ractx *_ra68bea1dbCtx) _ra68bea1dbLoop4() {
	__ractx._ra68bea1dbStep5()
	__ractx._ra68bea1dbIf6()
	{
		__ractx.t1 = strings.ToLower(filepath.Base(__ractx.v3))
		panic(_ra68bea1dbReturn)
	}
}
func (__ractx *_ra68bea1dbCtx) _ra68bea1dbPost13() {
	__ractx.v2++
}
func (__ractx *_ra68bea1dbCtx) _ra68bea1dbFor1() {
	__ractx._ra68bea1dbInit2()
	for __ractx._ra68bea1dbCond3() {
		if _ra68bea1dbRunLoop(1, func() {
			__ractx._ra68bea1dbLoop4()
		}) {
			return
		}
		__ractx._ra68bea1dbPost13()
	}
}
func (__ractx *_ra68bea1dbCtx) execute() {
	__ractx._ra68bea1dbFor1()
	{
		__ractx.t1 = ""
		panic(_ra68bea1dbReturn)
	}
}

var _ra68bea1dbReturn = &struct{}{}

type _ra68bea1dbLoop struct {
	id        int
	breakLoop bool
}

func _ra68bea1dbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra68bea1dbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra68bea1dbReturn {
		panic(value)
	}
}
func _ra68bea1dbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra68bea1dbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra68bea1dbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra68bea1dbLoop)
	if !_ra68bea1dbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
