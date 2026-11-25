package bash

import (
	"errors"
	"reassay/world"
)

type _ra1c2661d6Ctx struct {
	v0     *world.World
	v1     *step
	v2     string
	v3     Mount
	t4     string
	t5     []world.Pair
	t6     error
	v7     string
	v8     []world.Pair
	v9     error
	v10    stage
	defers []func()
	t12    []stage
}

func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6Step1() {
	__ractx.v7, __ractx.v8, __ractx.v9 = exec(__ractx.v0, __ractx.v1.inner, __ractx.v2, __ractx.v3)
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6Cond3() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6Then4() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, __ractx.v9
		panic(_ra1c2661d6Return)
	}
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6If2() {
	if __ractx._ra1c2661d6Cond3() {
		__ractx._ra1c2661d6Then4()
	}
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6Cond6() bool {
	return len(__ractx.v8) != 0
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6Then7() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, errors.New("pipe needs a stdout command on the left")
		panic(_ra1c2661d6Return)
	}
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6If5() {
	if __ractx._ra1c2661d6Cond6() {
		__ractx._ra1c2661d6Then7()
	}
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6RangeValue9() {
	__ractx.t12 = __ractx.v1.stages
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6Step11() {
	__ractx.v7, __ractx.v9 = applyFilter(__ractx.v7, __ractx.v10)
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6Cond13() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6Then14() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, __ractx.v9
		panic(_ra1c2661d6Return)
	}
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6If12() {
	if __ractx._ra1c2661d6Cond13() {
		__ractx._ra1c2661d6Then14()
	}
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6Loop10() {
	__ractx._ra1c2661d6Step11()
	__ractx._ra1c2661d6If12()
}
func (__ractx *_ra1c2661d6Ctx) _ra1c2661d6Range8() {
	__ractx._ra1c2661d6RangeValue9()
	for _, __ractx.v10 = range __ractx.t12 {
		if _ra1c2661d6RunLoop(1, func() {
			__ractx._ra1c2661d6Loop10()
		}) {
			return
		}
	}
}
func (__ractx *_ra1c2661d6Ctx) execute() {
	__ractx._ra1c2661d6Step1()
	__ractx._ra1c2661d6If2()
	__ractx._ra1c2661d6If5()
	__ractx._ra1c2661d6Range8()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = __ractx.v7, nil, nil
		panic(_ra1c2661d6Return)
	}
}
