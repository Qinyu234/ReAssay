package world

import "testing"

func TestLoadBaselineMissing(t *testing.T) {
	__ractx := &_ra7b8d24ceCtx{v0: t}
	defer func() {
		value := recover()
		_ra7b8d24ceRecoverReturn(value)
	}()
	defer func() {
		_ra7b8d24ceRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7b8d24ceCtx struct {
	v0     *testing.T
	v1     *World
	v2     *Snapshot
	v3     int64
	v4     bool
	v5     error
	defers []func()
}

func (__ractx *_ra7b8d24ceCtx) _ra7b8d24ceStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3, __ractx.v4, __ractx.v5 = __ractx.v1.LoadBaseline()
}
func (__ractx *_ra7b8d24ceCtx) _ra7b8d24ceCond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra7b8d24ceCtx) _ra7b8d24ceStep5() {
	__ractx.v0.Fatalf("a missing baseline is not an error: %v", __ractx.v5)
}
func (__ractx *_ra7b8d24ceCtx) _ra7b8d24ceThen4() {
	__ractx._ra7b8d24ceStep5()
}
func (__ractx *_ra7b8d24ceCtx) _ra7b8d24ceIf2() {
	if __ractx._ra7b8d24ceCond3() {
		__ractx._ra7b8d24ceThen4()
	}
}
func (__ractx *_ra7b8d24ceCtx) _ra7b8d24ceCond7() bool {
	return _raAny(func() bool {
		return __ractx.v2 != nil
	}, func() bool {
		return __ractx.v3 != 0
	}, func() bool {
		return __ractx.v4
	})
}
func (__ractx *_ra7b8d24ceCtx) _ra7b8d24ceStep9() {
	__ractx.v0.Fatalf("when missing = (%v, %d, %v), want (nil, 0, false)", __ractx.v2, __ractx.v3, __ractx.v4)
}
func (__ractx *_ra7b8d24ceCtx) _ra7b8d24ceThen8() {
	__ractx._ra7b8d24ceStep9()
}
func (__ractx *_ra7b8d24ceCtx) _ra7b8d24ceIf6() {
	if __ractx._ra7b8d24ceCond7() {
		__ractx._ra7b8d24ceThen8()
	}
}
func (__ractx *_ra7b8d24ceCtx) execute() {
	__ractx._ra7b8d24ceStep1()
	__ractx._ra7b8d24ceIf2()
	__ractx._ra7b8d24ceIf6()
}

var _ra7b8d24ceReturn = &struct{}{}

type _ra7b8d24ceLoop struct {
	id        int
	breakLoop bool
}

func _ra7b8d24ceRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7b8d24ceRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7b8d24ceReturn {
		panic(value)
	}
}
func _ra7b8d24ceRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7b8d24ceRecoverLoop(id, recover())
	}()
	fn()
	return
}
