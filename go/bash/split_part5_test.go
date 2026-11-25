package bash

import "reflect"

func (__ractx *_rac02a3d2fCtx) _rac02a3d2fStep5() {
	__ractx.v3, __ractx.v4 = Split(__ractx.v2.line)
}
func (__ractx *_rac02a3d2fCtx) _rac02a3d2fCond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rac02a3d2fCtx) _rac02a3d2fStep9() {
	__ractx.v0.Fatalf("Split(%q): %v", __ractx.v2.line, __ractx.v4)
}
func (__ractx *_rac02a3d2fCtx) _rac02a3d2fThen8() {
	__ractx._rac02a3d2fStep9()
}
func (__ractx *_rac02a3d2fCtx) _rac02a3d2fIf6() {
	if __ractx._rac02a3d2fCond7() {
		__ractx._rac02a3d2fThen8()
	}
}
func (__ractx *_rac02a3d2fCtx) _rac02a3d2fCond11() bool {
	return !reflect.DeepEqual(withoutPos(__ractx.v3), withoutPos(__ractx.v2.want))
}
func (__ractx *_rac02a3d2fCtx) _rac02a3d2fStep13() {
	__ractx.v0.Fatalf("Split(%q) = %v, want %v", __ractx.v2.line, __ractx.v3, __ractx.v2.want)
}
func (__ractx *_rac02a3d2fCtx) _rac02a3d2fThen12() {
	__ractx._rac02a3d2fStep13()
}
func (__ractx *_rac02a3d2fCtx) _rac02a3d2fIf10() {
	if __ractx._rac02a3d2fCond11() {
		__ractx._rac02a3d2fThen12()
	}
}
func (__ractx *_rac02a3d2fCtx) _rac02a3d2fLoop4() {
	__ractx._rac02a3d2fStep5()
	__ractx._rac02a3d2fIf6()
	__ractx._rac02a3d2fIf10()
}
func (__ractx *_rac02a3d2fCtx) _rac02a3d2fRange2() {
	__ractx._rac02a3d2fRangeValue3()
	for _, __ractx.v2 = range __ractx.t6 {
		if _rac02a3d2fRunLoop(1, func() {
			__ractx._rac02a3d2fLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_rac02a3d2fCtx) execute() {
	__ractx._rac02a3d2fStep1()
	__ractx._rac02a3d2fRange2()
}

var _rac02a3d2fReturn = &struct{}{}

type _rac02a3d2fLoop struct {
	id        int
	breakLoop bool
}

func _rac02a3d2fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac02a3d2fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac02a3d2fReturn {
		panic(value)
	}
}
func _rac02a3d2fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac02a3d2fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac02a3d2fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac02a3d2fLoop)
	if !_rac02a3d2fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac02a3d2fLoopMatches(signal _rac02a3d2fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
