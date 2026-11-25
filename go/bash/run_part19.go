package bash

import "reassay/world"

func (__ractx *_ra5da43a99Ctx) _ra5da43a99Step13() {
	__ractx.v5 += "/" + __ractx.v6
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Else12() {
	__ractx._ra5da43a99Step13()
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Step14() {
	__ractx.v7, __ractx.v8 = __ractx.v0.IsDir(__ractx.v5)
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Cond16() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Then17() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v8
		panic(_ra5da43a99Return)
	}
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99If15() {
	if __ractx._ra5da43a99Cond16() {
		__ractx._ra5da43a99Then17()
	}
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Cond19() bool {
	return __ractx.v7
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Then20() {
	panic(_ra5da43a99Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99If18() {
	if __ractx._ra5da43a99Cond19() {
		__ractx._ra5da43a99Then20()
	}
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Step21() {
	__ractx.v9, __ractx.v8 = applyPair(__ractx.v0, world.Op{Kind: world.KindMkdir, Path: __ractx.v5})
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Cond23() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Then24() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v4, __ractx.v8
		panic(_ra5da43a99Return)
	}
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99If22() {
	if __ractx._ra5da43a99Cond23() {
		__ractx._ra5da43a99Then24()
	}
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Step25() {
	__ractx.v4 = append(__ractx.v4, __ractx.v9)
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Loop4() {
	__ractx._ra5da43a99If5()
	__ractx._ra5da43a99If8()
	__ractx._ra5da43a99Step14()
	__ractx._ra5da43a99If15()
	__ractx._ra5da43a99If18()
	__ractx._ra5da43a99Step21()
	__ractx._ra5da43a99If22()
	__ractx._ra5da43a99Step25()
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Range2() {
	__ractx._ra5da43a99RangeValue3()
	for _, __ractx.v6 = range __ractx.t11 {
		if _ra5da43a99RunLoop(1, func() {
			__ractx._ra5da43a99Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra5da43a99Ctx) execute() {
	{
		__ractx.v4 = *new([]world.Pair)
	}
	__ractx._ra5da43a99Step1()
	__ractx._ra5da43a99Range2()
	{
		__ractx.t2, __ractx.t3 = __ractx.v4, nil
		panic(_ra5da43a99Return)
	}
}

var _ra5da43a99Return = &struct{}{}
