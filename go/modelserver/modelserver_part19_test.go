package modelserver_test

import (
	"net/http"
	"strings"
)

func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newServer(__ractx.v0, 2)
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Step2() {
	__ractx.v4 = chatBody("req-3", __ractx.v2.URL(), "hello", false)
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Step3() {
	__ractx.v5 = chatBody("req-3", __ractx.v2.URL(), "say something else", false)
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Cond5() bool {
	return __ractx.v6.StatusCode != http.StatusOK
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1IfInit6() {
	__ractx.v6, __ractx.v7 = post(__ractx.v0, __ractx.v3, __ractx.v1.Token(), __ractx.v4)
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Step8() {
	__ractx.v0.Fatalf("first call: %d %s", __ractx.v6.StatusCode, __ractx.v7)
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Then7() {
	__ractx._ra22a7ebc1Step8()
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1If4() {
	__ractx._ra22a7ebc1IfInit6()
	if __ractx._ra22a7ebc1Cond5() {
		__ractx._ra22a7ebc1Then7()
	}
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Step9() {
	__ractx.v8, __ractx.v9 = post(__ractx.v0, __ractx.v3, __ractx.v1.Token(), __ractx.v5)
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Cond11() bool {
	return __ractx.v8.StatusCode != http.StatusConflict
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Step13() {
	__ractx.v0.Fatalf("status code %d, want 409: %s", __ractx.v8.StatusCode, __ractx.v9)
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Then12() {
	__ractx._ra22a7ebc1Step13()
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1If10() {
	if __ractx._ra22a7ebc1Cond11() {
		__ractx._ra22a7ebc1Then12()
	}
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Cond15() bool {
	return !strings.Contains(string(__ractx.v9), "already used")
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Step17() {
	__ractx.v0.Fatalf("the error does not explain the id reuse: %s", __ractx.v9)
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1Then16() {
	__ractx._ra22a7ebc1Step17()
}
func (__ractx *_ra22a7ebc1Ctx) _ra22a7ebc1If14() {
	if __ractx._ra22a7ebc1Cond15() {
		__ractx._ra22a7ebc1Then16()
	}
}
func (__ractx *_ra22a7ebc1Ctx) execute() {
	__ractx._ra22a7ebc1Step1()
	__ractx._ra22a7ebc1Step2()
	__ractx._ra22a7ebc1Step3()
	__ractx._ra22a7ebc1If4()
	__ractx._ra22a7ebc1Step9()
	__ractx._ra22a7ebc1If10()
	__ractx._ra22a7ebc1If14()
}

var _ra22a7ebc1Return = &struct{}{}

type _ra22a7ebc1Loop struct {
	id        int
	breakLoop bool
}

func _ra22a7ebc1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
