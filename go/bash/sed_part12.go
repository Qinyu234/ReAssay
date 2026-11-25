package bash

import "strings"

func splitScripts(text string) (result1 []string) {
	__ractx := &_ra235871a6Ctx{v0: text}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra235871a6RecoverReturn(value)
	}()
	defer func() {
		_ra235871a6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra235871a6Ctx struct {
	v0     string
	t1     []string
	v2     []string
	v3     strings.Builder
	v4     bool
	v5     string
	defers []func()
	t7     []string
}

func (__ractx *_ra235871a6Ctx) _ra235871a6Step1() {
	__ractx.v4 = false
}
func (__ractx *_ra235871a6Ctx) _ra235871a6RangeValue3() {
	__ractx.t7 = strings.Split(__ractx.v0, ";")
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Step5() {
	__ractx.v5 = strings.TrimSpace(__ractx.v5)
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Cond7() bool {
	return __ractx.v4
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Step9() {
	__ractx.v3.WriteString(";")
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Step10() {
	__ractx.v3.WriteString(__ractx.v5)
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Then8() {
	__ractx._ra235871a6Step9()
	__ractx._ra235871a6Step10()
	panic(_ra235871a6Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra235871a6Ctx) _ra235871a6If6() {
	if __ractx._ra235871a6Cond7() {
		__ractx._ra235871a6Then8()
	}
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Cond12() bool {
	return __ractx.v5 == ""
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Then13() {
	panic(_ra235871a6Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra235871a6Ctx) _ra235871a6If11() {
	if __ractx._ra235871a6Cond12() {
		__ractx._ra235871a6Then13()
	}
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Cond15() bool {
	return isTextCommand(__ractx.v5)
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Step17() {
	__ractx.v4 = true
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Step18() {
	__ractx.v3.WriteString(__ractx.v5)
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Then16() {
	__ractx._ra235871a6Step17()
	__ractx._ra235871a6Step18()
	panic(_ra235871a6Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra235871a6Ctx) _ra235871a6If14() {
	if __ractx._ra235871a6Cond15() {
		__ractx._ra235871a6Then16()
	}
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Step19() {
	__ractx.v2 = append(__ractx.v2, __ractx.v5)
}
