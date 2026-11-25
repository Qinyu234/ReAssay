package modelserver_test

import "net/http"

func (__ractx *_rad35392d8Ctx) _rad35392d8Then8() {
	__ractx._rad35392d8Step9()
}
func (__ractx *_rad35392d8Ctx) _rad35392d8If6() {
	if __ractx._rad35392d8Cond7() {
		__ractx._rad35392d8Then8()
	}
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step10() {
	__ractx.v6["system"] = "prefix two"
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step11() {
	__ractx.v7, __ractx.v8 = postJSON(__ractx.v0, __ractx.v3,
		__ractx.v4, "/v1/sessions/"+__ractx.v5.ID+"/send", __ractx.v6)
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Cond13() bool {
	return __ractx.v7.StatusCode != http.StatusConflict
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step15() {
	__ractx.v0.Fatalf("prefix change status %d: %s", __ractx.v7.StatusCode, __ractx.v8)
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Then14() {
	__ractx._rad35392d8Step15()
}
func (__ractx *_rad35392d8Ctx) _rad35392d8If12() {
	if __ractx._rad35392d8Cond13() {
		__ractx._rad35392d8Then14()
	}
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step16() {
	__ractx.v6["system"] = "prefix one"
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step17() {
	__ractx.v6["prompt"] = "different"
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step18() {
	__ractx.v7, __ractx.v8 = postJSON(__ractx.v0, __ractx.v3,
		__ractx.v4, "/v1/sessions/"+__ractx.v5.ID+"/send", __ractx.v6)
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Cond20() bool {
	return __ractx.v7.StatusCode != http.StatusConflict
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step22() {
	__ractx.v0.Fatalf("prompt reuse status %d: %s", __ractx.v7.StatusCode, __ractx.v8)
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Then21() {
	__ractx._rad35392d8Step22()
}
func (__ractx *_rad35392d8Ctx) _rad35392d8If19() {
	if __ractx._rad35392d8Cond20() {
		__ractx._rad35392d8Then21()
	}
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Cond24() bool {
	return __ractx.v2.Hits() != 1
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step26() {
	__ractx.v0.Fatalf("vendor hits = %d", __ractx.v2.Hits())
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Then25() {
	__ractx._rad35392d8Step26()
}
func (__ractx *_rad35392d8Ctx) _rad35392d8If23() {
	if __ractx._rad35392d8Cond24() {
		__ractx._rad35392d8Then25()
	}
}
func (__ractx *_rad35392d8Ctx) execute() {
	__ractx._rad35392d8Step1()
	__ractx._rad35392d8Step2()
	__ractx._rad35392d8Step3()
	__ractx._rad35392d8Step4()
	__ractx._rad35392d8Step5()
	__ractx._rad35392d8If6()
	__ractx._rad35392d8Step10()
	__ractx._rad35392d8Step11()
	__ractx._rad35392d8If12()
	__ractx._rad35392d8Step16()
	__ractx._rad35392d8Step17()
	__ractx._rad35392d8Step18()
	__ractx._rad35392d8If19()
	__ractx._rad35392d8If23()
}

var _rad35392d8Return = &struct{}{}
