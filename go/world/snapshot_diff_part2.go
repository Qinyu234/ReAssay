package world

import "sort"

func (__ractx *_rac3861f8fCtx) _rac3861f8fRange1() {
	__ractx._rac3861f8fRangeValue2()
	for __ractx.v4, __ractx.v5 = range __ractx.t11 {
		if _rac3861f8fRunLoop(1, func() {
			__ractx._rac3861f8fLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fRangeValue16() {
	__ractx.t12 = __ractx.v0.Files
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fCond19() bool {
	return !__ractx.v9
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fIfInit20() {
	_, __ractx.v9 = __ractx.v1.Files[__ractx.v8]
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fStep22() {
	__ractx.v3.Removed = append(__ractx.v3.Removed, __ractx.v8)
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fThen21() {
	__ractx._rac3861f8fStep22()
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fIf18() {
	__ractx._rac3861f8fIfInit20()
	if __ractx._rac3861f8fCond19() {
		__ractx._rac3861f8fThen21()
	}
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fLoop17() {
	__ractx._rac3861f8fIf18()
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fRange15() {
	__ractx._rac3861f8fRangeValue16()
	for __ractx.v8 = range __ractx.t12 {
		if _rac3861f8fRunLoop(2, func() {
			__ractx._rac3861f8fLoop17()
		}) {
			return
		}
	}
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fStep23() {
	sort.Strings(__ractx.v3.Added)
	sort.Strings(__ractx.v3.Changed)
	sort.Strings(__ractx.v3.Removed)
}
func (__ractx *_rac3861f8fCtx) execute() {
	{
		__ractx.v3 = *new(Diff)
	}
	__ractx._rac3861f8fRange1()
	__ractx._rac3861f8fRange15()
	__ractx._rac3861f8fStep23()
	{
		__ractx.t2 = __ractx.v3
		panic(_rac3861f8fReturn)
	}
}

var _rac3861f8fReturn = &struct{}{}

type _rac3861f8fLoop struct {
	id        int
	breakLoop bool
}

func _rac3861f8fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac3861f8fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac3861f8fReturn {
		panic(value)
	}
}
func _rac3861f8fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac3861f8fRecoverLoop(id, recover())
	}()
	fn()
	return
}
