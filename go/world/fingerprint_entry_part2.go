package world

import (
	"fmt"
	"os"
)

func (__ractx *_ra82790c6Ctx) _ra82790c6Step18() {
	__ractx.v9, __ractx.v8 = os.ReadFile(__ractx.v1)
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Cond20() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Then21() {
	{
		__ractx.t4 = fmt.Errorf("read %s: %w", __ractx.v2, __ractx.v8)
		panic(_ra82790c6Return)
	}
}
func (__ractx *_ra82790c6Ctx) _ra82790c6If19() {
	if __ractx._ra82790c6Cond20() {
		__ractx._ra82790c6Then21()
	}
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Step22() {
	__ractx.v0[__ractx.v2] = DigestOf(__ractx.v9)
}
func (__ractx *_ra82790c6Ctx) _ra82790c6CaseBody10() {
	__ractx._ra82790c6Step11()
	__ractx._ra82790c6If12()
	__ractx._ra82790c6If15()
	__ractx._ra82790c6Step18()
	__ractx._ra82790c6If19()
	__ractx._ra82790c6Step22()
}
func (__ractx *_ra82790c6Ctx) _ra82790c6SwitchDefault23() {
	{
		__ractx.t4 = fmt.Errorf("state directory contains a link or non-regular file %s (%s):"+
			" refusing to follow", __ractx.v2, __ractx.v5.Mode())
		panic(_ra82790c6Return)
	}
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Case24() {
	if __ractx._ra82790c6Case9() {
		__ractx._ra82790c6CaseBody10()
		return
	} else {
		__ractx._ra82790c6SwitchDefault23()
	}
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Case25() {
	if __ractx._ra82790c6Case6() {
		__ractx._ra82790c6CaseBody7()
		return
	} else {
		__ractx._ra82790c6Case24()
	}
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Switch5() {
	__ractx._ra82790c6Case25()
}
func (__ractx *_ra82790c6Ctx) execute() {
	__ractx._ra82790c6Step1()
	__ractx._ra82790c6If2()
	__ractx._ra82790c6Switch5()
	{
		__ractx.t4 = nil
		panic(_ra82790c6Return)
	}
}

var _ra82790c6Return = &struct{}{}

type _ra82790c6Loop struct {
	id        int
	breakLoop bool
}

func _ra82790c6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra82790c6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra82790c6Return {
		panic(value)
	}
}
func _ra82790c6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra82790c6RecoverLoop(id, recover())
	}()
	fn()
	return
}
