package executor

import (
	"os/user"
	"strings"
)

func (__ractx *_ra36797f1fCtx) _ra36797f1fCond2() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra36797f1fCtx) _ra36797f1fIfInit3() {
	__ractx.v1, __ractx.v2 = user.Current()
}
func (__ractx *_ra36797f1fCtx) _ra36797f1fStep5() {
	__ractx.v3 = __ractx.v1.Username
}
func (__ractx *_ra36797f1fCtx) _ra36797f1fCond7() bool {
	return __ractx.v4 >= 0
}
func (__ractx *_ra36797f1fCtx) _ra36797f1fIfInit8() {
	__ractx.v4 = strings.LastIndexAny(__ractx.v3, `\/`)
}
func (__ractx *_ra36797f1fCtx) _ra36797f1fStep10() {
	__ractx.v3 = __ractx.v3[__ractx.v4+1:]
}
func (__ractx *_ra36797f1fCtx) _ra36797f1fThen9() {
	__ractx._ra36797f1fStep10()
}
func (__ractx *_ra36797f1fCtx) _ra36797f1fIf6() {
	__ractx._ra36797f1fIfInit8()
	if __ractx._ra36797f1fCond7() {
		__ractx._ra36797f1fThen9()
	}
}
func (__ractx *_ra36797f1fCtx) _ra36797f1fCond12() bool {
	return validMountName(__ractx.v3)
}
func (__ractx *_ra36797f1fCtx) _ra36797f1fThen13() {
	{
		__ractx.t0 = __ractx.v3
		panic(_ra36797f1fReturn)
	}
}
func (__ractx *_ra36797f1fCtx) _ra36797f1fIf11() {
	if __ractx._ra36797f1fCond12() {
		__ractx._ra36797f1fThen13()
	}
}
func (__ractx *_ra36797f1fCtx) _ra36797f1fThen4() {
	__ractx._ra36797f1fStep5()
	__ractx._ra36797f1fIf6()
	__ractx._ra36797f1fIf11()
}
func (__ractx *_ra36797f1fCtx) _ra36797f1fIf1() {
	__ractx._ra36797f1fIfInit3()
	if __ractx._ra36797f1fCond2() {
		__ractx._ra36797f1fThen4()
	}
}
func (__ractx *_ra36797f1fCtx) execute() {
	__ractx._ra36797f1fIf1()
	{
		__ractx.t0 = "me"
		panic(_ra36797f1fReturn)
	}
}

var _ra36797f1fReturn = &struct{}{}

type _ra36797f1fLoop struct {
	id        int
	breakLoop bool
}

func _ra36797f1fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra36797f1fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra36797f1fReturn {
		panic(value)
	}
}
func _ra36797f1fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra36797f1fRecoverLoop(id, recover())
	}()
	fn()
	return
}
