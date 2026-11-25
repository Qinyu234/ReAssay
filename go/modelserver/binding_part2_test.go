package modelserver_test

import "io"

func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Cond9() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Step11() {
	__ractx.v0.Fatalf("build request: %v", __ractx.v8)
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Then10() {
	__ractx._ra252d6ad5Step11()
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5If8() {
	if __ractx._ra252d6ad5Cond9() {
		__ractx._ra252d6ad5Then10()
	}
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Step12() {
	__ractx.v9.Header.Set("Content-Type", "application/json")
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Cond14() bool {
	return __ractx.v2 != ""
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Step16() {
	__ractx.v9.Header.Set("Authorization", "Bearer "+__ractx.v2)
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Then15() {
	__ractx._ra252d6ad5Step16()
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5If13() {
	if __ractx._ra252d6ad5Cond14() {
		__ractx._ra252d6ad5Then15()
	}
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Step17() {
	__ractx.v10, __ractx.v8 = __ractx.v1.Client().Do(__ractx.v9)
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Cond19() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Step21() {
	__ractx.v0.Fatalf("send request: %v", __ractx.v8)
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Then20() {
	__ractx._ra252d6ad5Step21()
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5If18() {
	if __ractx._ra252d6ad5Cond19() {
		__ractx._ra252d6ad5Then20()
	}
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Step22() {
	__ractx.v11, __ractx.v8 = io.ReadAll(__ractx.v10.Body)
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Cond24() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Step26() {
	__ractx.v0.Fatalf("read response: %v", __ractx.v8)
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Then25() {
	__ractx._ra252d6ad5Step26()
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5If23() {
	if __ractx._ra252d6ad5Cond24() {
		__ractx._ra252d6ad5Then25()
	}
}
