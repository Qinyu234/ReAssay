package bash

func (__ractx *_ra83a6670eCtx) _ra83a6670eCond5() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eIfInit6() {
	_, __ractx.v2 = Split(__ractx.v1)
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eStep8() {
	__ractx.v0.Errorf("accepted free shell: %q", __ractx.v1)
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eThen7() {
	__ractx._ra83a6670eStep8()
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eIf4() {
	__ractx._ra83a6670eIfInit6()
	if __ractx._ra83a6670eCond5() {
		__ractx._ra83a6670eThen7()
	}
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eLoop3() {
	__ractx._ra83a6670eIf4()
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eRange1() {
	__ractx._ra83a6670eRangeValue2()
	for _, __ractx.v1 = range __ractx.t6 {
		if _ra83a6670eRunLoop(1, func() {
			__ractx._ra83a6670eLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eRangeValue10() {
	__ractx.t7 = []string{`echo "a & b"`, `echo 'a & b'`}
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eCond13() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eIfInit14() {
	_, __ractx.v4 = Split(__ractx.v3)
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eStep16() {
	__ractx.v0.Errorf("rejected literal: %q: %v", __ractx.v3, __ractx.v4)
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eThen15() {
	__ractx._ra83a6670eStep16()
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eIf12() {
	__ractx._ra83a6670eIfInit14()
	if __ractx._ra83a6670eCond13() {
		__ractx._ra83a6670eThen15()
	}
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eLoop11() {
	__ractx._ra83a6670eIf12()
}
func (__ractx *_ra83a6670eCtx) _ra83a6670eRange9() {
	__ractx._ra83a6670eRangeValue10()
	for _, __ractx.v3 = range __ractx.t7 {
		if _ra83a6670eRunLoop(2, func() {
			__ractx._ra83a6670eLoop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra83a6670eCtx) execute() {
	__ractx._ra83a6670eRange1()
	__ractx._ra83a6670eRange9()
}

var _ra83a6670eReturn = &struct{}{}

type _ra83a6670eLoop struct {
	id        int
	breakLoop bool
}

func _ra83a6670eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
