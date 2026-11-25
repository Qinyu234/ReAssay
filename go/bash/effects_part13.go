package bash

import (
	"sort"
	"strings"
)

func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Range2() {
	__ractx._ra2c61a3e6RangeValue3()
	for _, __ractx.v4 = range __ractx.t10 {
		if _ra2c61a3e6RunLoop(1, func() {
			__ractx._ra2c61a3e6Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6RangeValue11() {
	__ractx.t11 = strings.Split(__ractx.v1, "\n")
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Step13() {
	__ractx.v8 = strings.Fields(__ractx.v7)
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Cond15() bool {
	return len(__ractx.v8) == 0 || __ractx.v3[__ractx.v8[0]]
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Then16() {
	panic(_ra2c61a3e6Loop{id: 2, breakLoop: false})
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6If14() {
	if __ractx._ra2c61a3e6Cond15() {
		__ractx._ra2c61a3e6Then16()
	}
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Step17() {
	__ractx.v6 = append(__ractx.v6, __ractx.v8[0])
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Loop12() {
	__ractx._ra2c61a3e6Step13()
	__ractx._ra2c61a3e6If14()
	__ractx._ra2c61a3e6Step17()
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Range10() {
	__ractx._ra2c61a3e6RangeValue11()
	for _, __ractx.v7 = range __ractx.t11 {
		if _ra2c61a3e6RunLoop(2, func() {
			__ractx._ra2c61a3e6Loop12()
		}) {
			return
		}
	}
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Step18() {
	sort.Strings(__ractx.v6)
}
func (__ractx *_ra2c61a3e6Ctx) execute() {
	__ractx._ra2c61a3e6Step1()
	__ractx._ra2c61a3e6Range2()
	{
		__ractx.v6 = *new([]string)
	}
	__ractx._ra2c61a3e6Range10()
	__ractx._ra2c61a3e6Step18()
	{
		__ractx.t2 = __ractx.v6
		panic(_ra2c61a3e6Return)
	}
}

var _ra2c61a3e6Return = &struct{}{}

type _ra2c61a3e6Loop struct {
	id        int
	breakLoop bool
}

func _ra2c61a3e6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2c61a3e6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2c61a3e6Return {
		panic(value)
	}
}
func _ra2c61a3e6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2c61a3e6RecoverLoop(id, recover())
	}()
	fn()
	return
}
