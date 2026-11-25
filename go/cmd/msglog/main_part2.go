package main

import (
	"flag"
	"fmt"
	"os"
)

func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step22() {
	fail(__ractx.v6.Error())
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Then21() {
	__ractx._ra38fd3808Step22()
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808If18() {
	__ractx._ra38fd3808IfInit20()
	if __ractx._ra38fd3808Cond19() {
		__ractx._ra38fd3808Then21()
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Then8() {
	__ractx._ra38fd3808If9()
	__ractx._ra38fd3808Step13()
	__ractx._ra38fd3808If14()
	__ractx._ra38fd3808If18()
	{
		panic(_ra38fd3808Return)
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808If6() {
	if __ractx._ra38fd3808Cond7() {
		__ractx._ra38fd3808Then8()
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step23() {
	__ractx.v7, __ractx.v3 = __ractx.v2.List()
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Cond25() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step27() {
	fail(__ractx.v3.Error())
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Then26() {
	__ractx._ra38fd3808Step27()
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808If24() {
	if __ractx._ra38fd3808Cond25() {
		__ractx._ra38fd3808Then26()
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Cond29() bool {
	return len(__ractx.v7) == 0
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step31() {
	fmt.Fprintln(os.Stderr, "no records yet")
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Then30() {
	__ractx._ra38fd3808Step31()
	{
		panic(_ra38fd3808Return)
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808If28() {
	if __ractx._ra38fd3808Cond29() {
		__ractx._ra38fd3808Then30()
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Cond33() bool {
	return flag.NArg() == 1
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step35() {
	__ractx.v8, __ractx.v9 = __ractx.v2.Load(flag.Arg(0))
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Cond37() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step39() {
	fail(__ractx.v9.Error())
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Then38() {
	__ractx._ra38fd3808Step39()
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808If36() {
	if __ractx._ra38fd3808Cond37() {
		__ractx._ra38fd3808Then38()
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step40() {
	show(__ractx.v8)
}
