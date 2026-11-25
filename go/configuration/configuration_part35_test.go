package configuration_test

import "os"

func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aCond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIfInit10() {
	__ractx.v4 = os.WriteFile(__ractx.v1, []byte("  \n"), 0o600)
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep12() {
	__ractx.v0.Fatalf("WriteFile: %v", __ractx.v4)
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aThen11() {
	__ractx._ra9dc4ba1aStep12()
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIf8() {
	__ractx._ra9dc4ba1aIfInit10()
	if __ractx._ra9dc4ba1aCond9() {
		__ractx._ra9dc4ba1aThen11()
	}
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aCond14() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIfInit15() {
	__ractx.v5 = __ractx.v2.Reload()
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep17() {
	__ractx.v0.Fatalf("Reload empty: %v", __ractx.v5)
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aThen16() {
	__ractx._ra9dc4ba1aStep17()
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIf13() {
	__ractx._ra9dc4ba1aIfInit15()
	if __ractx._ra9dc4ba1aCond14() {
		__ractx._ra9dc4ba1aThen16()
	}
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep18() {
	__ractx.v6, __ractx.v7 = __ractx.v2.List()
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aCond20() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep22() {
	__ractx.v0.Fatalf("List after empty Reload: %v", __ractx.v7)
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aThen21() {
	__ractx._ra9dc4ba1aStep22()
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIf19() {
	if __ractx._ra9dc4ba1aCond20() {
		__ractx._ra9dc4ba1aThen21()
	}
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aCond24() bool {
	return len(__ractx.v6) != 0
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep26() {
	__ractx.v0.Fatalf("list after empty Reload = %+v", __ractx.v6)
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aThen25() {
	__ractx._ra9dc4ba1aStep26()
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIf23() {
	if __ractx._ra9dc4ba1aCond24() {
		__ractx._ra9dc4ba1aThen25()
	}
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aCond28() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIfInit29() {
	__ractx.v8 = os.Remove(__ractx.v1)
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep31() {
	__ractx.v0.Fatalf("Remove: %v", __ractx.v8)
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aThen30() {
	__ractx._ra9dc4ba1aStep31()
}
