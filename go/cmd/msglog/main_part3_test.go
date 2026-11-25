package main

import (
	"encoding/json"
	"strings"
)

func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02IfInit4() {
	__ractx.v3 = writeJSONL(&__ractx.v2, __ractx.v1)
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Then5() {
	__ractx._rac2ab4a02Step6()
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02If2() {
	__ractx._rac2ab4a02IfInit4()
	if __ractx._rac2ab4a02Cond3() {
		__ractx._rac2ab4a02Then5()
	}
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Step7() {
	__ractx.v4 = strings.Split(strings.TrimRight(__ractx.v2.String(), "\n"), "\n")
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Cond9() bool {
	return len(__ractx.v4) != 3
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Step11() {
	__ractx.v0.Fatalf("exported %d lines, want 3: %q", len(__ractx.v4), __ractx.v2.String())
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Then10() {
	__ractx._rac2ab4a02Step11()
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02If8() {
	if __ractx._rac2ab4a02Cond9() {
		__ractx._rac2ab4a02Then10()
	}
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Cond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02IfInit14() {
	__ractx.v6 = json.Unmarshal([]byte(__ractx.v4[0]), &__ractx.v5)
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Step16() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Then15() {
	__ractx._rac2ab4a02Step16()
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02If12() {
	__ractx._rac2ab4a02IfInit14()
	if __ractx._rac2ab4a02Cond13() {
		__ractx._rac2ab4a02Then15()
	}
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Cond18() bool {
	return __ractx.v5.Type != "session" || __ractx.v5.ID != "s1"
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Step20() {
	__ractx.v0.Fatalf("first line is not a session header: %+v", __ractx.v5)
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Then19() {
	__ractx._rac2ab4a02Step20()
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02If17() {
	if __ractx._rac2ab4a02Cond18() {
		__ractx._rac2ab4a02Then19()
	}
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Cond22() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02IfInit23() {
	__ractx.v8 = json.Unmarshal([]byte(__ractx.v4[1]), &__ractx.v7)
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Step25() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Then24() {
	__ractx._rac2ab4a02Step25()
}
