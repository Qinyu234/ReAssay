package bash

import (
	"errors"
	"strings"
)

func (__ractx *_rad62501a5Ctx) _rad62501a5Step1() {
	__ractx.v4 = false
}
func (__ractx *_rad62501a5Ctx) _rad62501a5RangeValue3() {
	__ractx.t7 = __ractx.v0
}
func (__ractx *_rad62501a5Ctx) _rad62501a5Cond6() bool {
	return strings.HasPrefix(__ractx.v5, "-") && len(__ractx.v5) > 1
}
func (__ractx *_rad62501a5Ctx) _rad62501a5Cond9() bool {
	return __ractx.v5 == "-a"
}
func (__ractx *_rad62501a5Ctx) _rad62501a5Then10() {
	panic(_rad62501a5Loop{id: 1, breakLoop: false})
}
func (__ractx *_rad62501a5Ctx) _rad62501a5If8() {
	if __ractx._rad62501a5Cond9() {
		__ractx._rad62501a5Then10()
	}
}
func (__ractx *_rad62501a5Ctx) _rad62501a5Cond12() bool {
	return strings.Contains(__ractx.v5, "l")
}
func (__ractx *_rad62501a5Ctx) _rad62501a5Then13() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("ls -l is not representable: the world is (path, bytes)")
		panic(_rad62501a5Return)
	}
}
func (__ractx *_rad62501a5Ctx) _rad62501a5If11() {
	if __ractx._rad62501a5Cond12() {
		__ractx._rad62501a5Then13()
	}
}
func (__ractx *_rad62501a5Ctx) _rad62501a5Then7() {
	__ractx._rad62501a5If8()
	__ractx._rad62501a5If11()
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("ls supports only -a")
		panic(_rad62501a5Return)
	}
}
func (__ractx *_rad62501a5Ctx) _rad62501a5If5() {
	if __ractx._rad62501a5Cond6() {
		__ractx._rad62501a5Then7()
	}
}
func (__ractx *_rad62501a5Ctx) _rad62501a5Cond15() bool {
	return __ractx.v4
}
func (__ractx *_rad62501a5Ctx) _rad62501a5Then16() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("ls takes at most one path")
		panic(_rad62501a5Return)
	}
}
func (__ractx *_rad62501a5Ctx) _rad62501a5If14() {
	if __ractx._rad62501a5Cond15() {
		__ractx._rad62501a5Then16()
	}
}
func (__ractx *_rad62501a5Ctx) _rad62501a5Step17() {
	__ractx.v3, __ractx.v4 = __ractx.v5, true
}
func (__ractx *_rad62501a5Ctx) _rad62501a5Loop4() {
	__ractx._rad62501a5If5()
	__ractx._rad62501a5If14()
	__ractx._rad62501a5Step17()
}
func (__ractx *_rad62501a5Ctx) _rad62501a5Range2() {
	__ractx._rad62501a5RangeValue3()
	for _, __ractx.v5 = range __ractx.t7 {
		if _rad62501a5RunLoop(1, func() {
			__ractx._rad62501a5Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_rad62501a5Ctx) execute() {
	{
		__ractx.v3 = *new(string)
	}
	__ractx._rad62501a5Step1()
	__ractx._rad62501a5Range2()
	{
		__ractx.t1, __ractx.t2 = &step{kind: stepLs, path: __ractx.v3}, nil
		panic(_rad62501a5Return)
	}
}
