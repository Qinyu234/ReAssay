package main

import "fmt"

func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then11() {
	{
		__ractx.t5 = __ractx.v7
		panic(_rafdb3cfb8Return)
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If9() {
	if __ractx._rafdb3cfb8Cond10() {
		__ractx._rafdb3cfb8Then11()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step12() {
	__ractx.v9, __ractx.v7 = __ractx.v8.Records()
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond14() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then15() {
	{
		__ractx.t5 = __ractx.v7
		panic(_rafdb3cfb8Return)
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If13() {
	if __ractx._rafdb3cfb8Cond14() {
		__ractx._rafdb3cfb8Then15()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond17() bool {
	return len(__ractx.v9) == 0
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then18() {
	{
		__ractx.t5 = fmt.Errorf("the chain is empty: %s", __ractx.v8.Path())
		panic(_rafdb3cfb8Return)
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If16() {
	if __ractx._rafdb3cfb8Cond17() {
		__ractx._rafdb3cfb8Then18()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond20() bool {
	return __ractx.v2
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8RangeValue23() {
	__ractx.t26 = __ractx.v9
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step25() {
	__ractx.v11 = __ractx.v10.Group
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond27() bool {
	return __ractx.v11 == ""
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step29() {
	__ractx.v11 = "—"
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then28() {
	__ractx._rafdb3cfb8Step29()
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If26() {
	if __ractx._rafdb3cfb8Cond27() {
		__ractx._rafdb3cfb8Then28()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step30() {
	fmt.Printf("%d\t%s\tgroup %s\t%d operations\n", __ractx.v10.Seq, __ractx.v10.Cmd, __ractx.v11, len(__ractx.v10.Pairs))
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Loop24() {
	__ractx._rafdb3cfb8Step25()
	__ractx._rafdb3cfb8If26()
	__ractx._rafdb3cfb8Step30()
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Range22() {
	__ractx._rafdb3cfb8RangeValue23()
	for _, __ractx.v10 = range __ractx.t26 {
		if _rafdb3cfb8RunLoop(1, func() {
			__ractx._rafdb3cfb8Loop24()
		}) {
			return
		}
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond32() bool {
	return __ractx.v14 != nil
}
