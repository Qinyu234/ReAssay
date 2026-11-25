package cases

import "fmt"

func (__ractx *_rad570d438Ctx) _rad570d438If13() {
	if __ractx._rad570d438Cond14() {
		__ractx._rad570d438Then15()
	}
}
func (__ractx *_rad570d438Ctx) _rad570d438Step16() {
	__ractx.v7[__ractx.v9.ID] = true
	__ractx.v6[__ractx.v9.Lang]++
}
func (__ractx *_rad570d438Ctx) _rad570d438Step17() {
	__ractx.v5 = append(__ractx.v5, __ractx.v9)
}
func (__ractx *_rad570d438Ctx) _rad570d438Loop8() {
	__ractx._rad570d438Step9()
	__ractx._rad570d438If10()
	__ractx._rad570d438If13()
	__ractx._rad570d438Step16()
	__ractx._rad570d438Step17()
}
func (__ractx *_rad570d438Ctx) _rad570d438Range6() {
	__ractx._rad570d438RangeValue7()
	for _, __ractx.v8 = range __ractx.t13 {
		if _rad570d438RunLoop(1, func() {
			__ractx._rad570d438Loop8()
		}) {
			return
		}
	}
}
func (__ractx *_rad570d438Ctx) _rad570d438RangeValue19() {
	__ractx.t14 = RequiredLanguages
}
func (__ractx *_rad570d438Ctx) _rad570d438Cond22() bool {
	return __ractx.v6[__ractx.v11] != 1
}
func (__ractx *_rad570d438Ctx) _rad570d438Then23() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("suite requires one %s case, found %d", __ractx.v11, __ractx.v6[__ractx.v11])
		panic(_rad570d438Return)
	}
}
func (__ractx *_rad570d438Ctx) _rad570d438If21() {
	if __ractx._rad570d438Cond22() {
		__ractx._rad570d438Then23()
	}
}
func (__ractx *_rad570d438Ctx) _rad570d438Loop20() {
	__ractx._rad570d438If21()
}
func (__ractx *_rad570d438Ctx) _rad570d438Range18() {
	__ractx._rad570d438RangeValue19()
	for _, __ractx.v11 = range __ractx.t14 {
		if _rad570d438RunLoop(2, func() {
			__ractx._rad570d438Loop20()
		}) {
			return
		}
	}
}
func (__ractx *_rad570d438Ctx) _rad570d438Cond25() bool {
	return len(__ractx.v5) != len(RequiredLanguages)
}
func (__ractx *_rad570d438Ctx) _rad570d438Then26() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("suite requires %d cases, found %d", len(RequiredLanguages), len(__ractx.v5))
		panic(_rad570d438Return)
	}
}
func (__ractx *_rad570d438Ctx) _rad570d438If24() {
	if __ractx._rad570d438Cond25() {
		__ractx._rad570d438Then26()
	}
}
func (__ractx *_rad570d438Ctx) execute() {
	__ractx._rad570d438Step1()
	__ractx._rad570d438If2()
	__ractx._rad570d438Step5()
	__ractx._rad570d438Range6()
	__ractx._rad570d438Range18()
	__ractx._rad570d438If24()
	{
		__ractx.t1, __ractx.t2 = __ractx.v5, nil
		panic(_rad570d438Return)
	}
}

var _rad570d438Return = &struct{}{}

type _rad570d438Loop struct {
	id        int
	breakLoop bool
}
