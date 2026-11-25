package store

import (
	"fmt"
	"strings"
)

func RenderTodo(items []TodoItem) (result1 string) {
	__ractx := &_ra6b484f38Ctx{v0: items}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra6b484f38RecoverReturn(value)
	}()
	defer func() {
		_ra6b484f38RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6b484f38Ctx struct {
	v0     []TodoItem
	t1     string
	v2     strings.Builder
	v3     TodoItem
	v4     string
	defers []func()
	t6     []TodoItem
	t7     string
}

func (__ractx *_ra6b484f38Ctx) _ra6b484f38RangeValue2() {
	__ractx.t6 = __ractx.v0
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38Step4() {
	__ractx.v4 = "☐"
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38Case6() bool {
	return __ractx.t7 == "in_progress"
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38Step8() {
	__ractx.v4 = "▸"
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38CaseBody7() {
	__ractx._ra6b484f38Step8()
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38Case9() bool {
	return __ractx.t7 == "done"
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38Step11() {
	__ractx.v4 = "☑"
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38CaseBody10() {
	__ractx._ra6b484f38Step11()
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38SwitchEnd12() {
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38Case13() {
	if __ractx._ra6b484f38Case9() {
		__ractx._ra6b484f38CaseBody10()
		return
	} else {
		__ractx._ra6b484f38SwitchEnd12()
	}
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38Case14() {
	if __ractx._ra6b484f38Case6() {
		__ractx._ra6b484f38CaseBody7()
		return
	} else {
		__ractx._ra6b484f38Case13()
	}
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38Switch5() {
	__ractx.t7 = __ractx.v3.Status
	__ractx._ra6b484f38Case14()
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38Step15() {
	fmt.Fprintf(&__ractx.v2, "  %s %s\n", __ractx.v4, __ractx.v3.Content)
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38Loop3() {
	__ractx._ra6b484f38Step4()
	__ractx._ra6b484f38Switch5()
	__ractx._ra6b484f38Step15()
}
func (__ractx *_ra6b484f38Ctx) _ra6b484f38Range1() {
	__ractx._ra6b484f38RangeValue2()
	for _, __ractx.v3 = range __ractx.t6 {
		if _ra6b484f38RunLoop(1, func() {
			__ractx._ra6b484f38Loop3()
		}) {
			return
		}
	}
}
