package world

import (
	"errors"
	"io/fs"
)

func (__ractx *_ra7cce4c1aCtx) _ra7cce4c1aCond6() bool {
	return __ractx.v6 != nil && !errors.Is(__ractx.v6, fs.ErrNotExist)
}
func (__ractx *_ra7cce4c1aCtx) _ra7cce4c1aIfInit7() {
	__ractx.v6 = checkRegular(__ractx.v4)
}
func (__ractx *_ra7cce4c1aCtx) _ra7cce4c1aThen8() {
	{
		__ractx.t3 = __ractx.v6
		panic(_ra7cce4c1aReturn)
	}
}
func (__ractx *_ra7cce4c1aCtx) _ra7cce4c1aIf5() {
	__ractx._ra7cce4c1aIfInit7()
	if __ractx._ra7cce4c1aCond6() {
		__ractx._ra7cce4c1aThen8()
	}
}
func (__ractx *_ra7cce4c1aCtx) _ra7cce4c1aCond10() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra7cce4c1aCtx) _ra7cce4c1aIfInit11() {
	__ractx.v7 = __ractx.v0.clearHiddenMarker(__ractx.v1)
}
func (__ractx *_ra7cce4c1aCtx) _ra7cce4c1aThen12() {
	{
		__ractx.t3 = __ractx.v7
		panic(_ra7cce4c1aReturn)
	}
}
func (__ractx *_ra7cce4c1aCtx) _ra7cce4c1aIf9() {
	__ractx._ra7cce4c1aIfInit11()
	if __ractx._ra7cce4c1aCond10() {
		__ractx._ra7cce4c1aThen12()
	}
}
func (__ractx *_ra7cce4c1aCtx) execute() {
	{
		deferFn := __ractx.v0.invalidateNames
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra7cce4c1aStep1()
	__ractx._ra7cce4c1aIf2()
	__ractx._ra7cce4c1aIf5()
	__ractx._ra7cce4c1aIf9()
	{
		__ractx.t3 = writeAtomically(__ractx.v4, __ractx.v2)
		panic(_ra7cce4c1aReturn)
	}
}

var _ra7cce4c1aReturn = &struct{}{}

type _ra7cce4c1aLoop struct {
	id        int
	breakLoop bool
}

func _ra7cce4c1aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7cce4c1aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7cce4c1aReturn {
		panic(value)
	}
}
func _ra7cce4c1aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7cce4c1aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7cce4c1aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7cce4c1aLoop)
	if !_ra7cce4c1aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7cce4c1aLoopMatches(signal _ra7cce4c1aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
