package main

import "fmt"

func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8IfInit33() {
	__ractx.v12, __ractx.v13, __ractx.v14 = __ractx.v8.HeadHash()
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then34() {
	{
		__ractx.t5 = __ractx.v14
		panic(_rafdb3cfb8Return)
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If31() {
	__ractx._rafdb3cfb8IfInit33()
	if __ractx._rafdb3cfb8Cond32() {
		__ractx._rafdb3cfb8Then34()
		return
	} else {
		__ractx._rafdb3cfb8Else35()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond37() bool {
	return __ractx.v13
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step39() {
	fmt.Printf("chain head %d digest %s\n", __ractx.v9[len(__ractx.v9)-1].Seq, __ractx.v12[:16])
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then38() {
	__ractx._rafdb3cfb8Step39()
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If36() {
	if __ractx._rafdb3cfb8Cond37() {
		__ractx._rafdb3cfb8Then38()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Else35() {
	__ractx._rafdb3cfb8If36()
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then21() {
	__ractx._rafdb3cfb8Range22()
	__ractx._rafdb3cfb8If31()
	{
		__ractx.t5 = nil
		panic(_rafdb3cfb8Return)
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If19() {
	if __ractx._rafdb3cfb8Cond20() {
		__ractx._rafdb3cfb8Then21()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step40() {
	__ractx.v15 = __ractx.v3 != "" || __ractx.v4
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond42() bool {
	return __ractx.v15
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond45() bool {
	return __ractx.v4
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step47() {
	__ractx.v3 = __ractx.v9[len(__ractx.v9)-1].Group
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then46() {
	__ractx._rafdb3cfb8Step47()
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If44() {
	if __ractx._rafdb3cfb8Cond45() {
		__ractx._rafdb3cfb8Then46()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond49() bool {
	return __ractx.v3 != __ractx.v16
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8IfInit50() {
	__ractx.v16 = __ractx.v9[len(__ractx.v9)-1].Group
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then51() {
	{
		__ractx.t5 = fmt.Errorf("group %s is not at the chain tail, so it cannot be undone alone", __ractx.v3)
		panic(_rafdb3cfb8Return)
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If48() {
	__ractx._rafdb3cfb8IfInit50()
	if __ractx._rafdb3cfb8Cond49() {
		__ractx._rafdb3cfb8Then51()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Init53() {
	__ractx.v18 = len(__ractx.v9) - 1
}
