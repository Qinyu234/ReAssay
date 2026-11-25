package main

import (
	"context"
	"os"
	"reassay/store"
)

func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2If13() {
	if __ractx._ra88dd2ea2Cond14() {
		__ractx._ra88dd2ea2Then15()
	}
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step17() {
	__ractx.v3, __ractx.v2 = os.Getwd()
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Cond19() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step21() {
	fail(__ractx.v2.Error())
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Then20() {
	__ractx._ra88dd2ea2Step21()
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2If18() {
	if __ractx._ra88dd2ea2Cond19() {
		__ractx._ra88dd2ea2Then20()
	}
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step22() {
	__ractx.v4, __ractx.v2 = store.Open(firstNonEmpty(__ractx.v0.db, os.Getenv("REASSAY_DB")))
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Cond24() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step26() {
	fail(__ractx.v2.Error())
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Then25() {
	__ractx._ra88dd2ea2Step26()
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2If23() {
	if __ractx._ra88dd2ea2Cond24() {
		__ractx._ra88dd2ea2Then25()
	}
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step27() {
	__ractx.v5, __ractx.v2 = __ractx.v4.Resume(__ractx.v3, __ractx.v0.provider, __ractx.v0.model)
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Cond29() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step31() {
	fail(__ractx.v2.Error())
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Then30() {
	__ractx._ra88dd2ea2Step31()
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2If28() {
	if __ractx._ra88dd2ea2Cond29() {
		__ractx._ra88dd2ea2Then30()
	}
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Cond33() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2IfInit34() {
	__ractx.v6 = runTurn(context.Background(), __ractx.v0, __ractx.v3, __ractx.v1, __ractx.v5)
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step36() {
	fail(__ractx.v6.Error())
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Then35() {
	__ractx._ra88dd2ea2Step36()
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2If32() {
	__ractx._ra88dd2ea2IfInit34()
	if __ractx._ra88dd2ea2Cond33() {
		__ractx._ra88dd2ea2Then35()
	}
}
