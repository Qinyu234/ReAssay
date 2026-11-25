package main

import (
	"fmt"
	"os"
	"reassay/llm"
	"reassay/store"
)

func (__ractx *_ra5711ae89Ctx) _ra5711ae89Then16() {
	{
		__ractx.t10 = fmt.Errorf("%s (and the log could not be written either: %s)", __ractx.v8, __ractx.v13)
		panic(_ra5711ae89Return)
	}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89If13() {
	__ractx._ra5711ae89IfInit15()
	if __ractx._ra5711ae89Cond14() {
		__ractx._ra5711ae89Then16()
	}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Then11() {
	__ractx._ra5711ae89Step12()
	__ractx._ra5711ae89If13()
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89If9() {
	if __ractx._ra5711ae89Cond10() {
		__ractx._ra5711ae89Then11()
	}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Then8() {
	__ractx._ra5711ae89If9()
	{
		__ractx.t10 = __ractx.v8
		panic(_ra5711ae89Return)
	}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89If6() {
	if __ractx._ra5711ae89Cond7() {
		__ractx._ra5711ae89Then8()
	}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Cond18() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Then19() {
	{
		__ractx.t10 = fmt.Errorf("no answer was received this turn (resp is nil)")
		panic(_ra5711ae89Return)
	}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89If17() {
	if __ractx._ra5711ae89Cond18() {
		__ractx._ra5711ae89Then19()
	}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Cond21() bool {
	return __ractx.v5 == nil
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Step23() {
	__ractx.v5 = []llm.Message{{Role: "user", Text: __ractx.v3}, {Role: "assistant", Text: __ractx.v4.Text}}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Then22() {
	__ractx._ra5711ae89Step23()
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89If20() {
	if __ractx._ra5711ae89Cond21() {
		__ractx._ra5711ae89Then22()
	}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Cond25() bool {
	return __ractx.v14 != nil
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89IfInit26() {
	__ractx.v14 = __ractx.v0.Append(toEvents(__ractx.v11, __ractx.v4, __ractx.v7, store.LastID(__ractx.v1), __ractx.v6)...)
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Then27() {
	{
		__ractx.t10 = fmt.Errorf("got the answer, but writing the log failed: %w", __ractx.v14)
		panic(_ra5711ae89Return)
	}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89If24() {
	__ractx._ra5711ae89IfInit26()
	if __ractx._ra5711ae89Cond25() {
		__ractx._ra5711ae89Then27()
	}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Cond29() bool {
	return __ractx.v9 && len(__ractx.v4.Raw) > 0
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Step31() {
	fmt.Fprintf(os.Stderr, "%s\n", __ractx.v4.Raw)
}
