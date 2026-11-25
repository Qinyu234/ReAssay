package bash

import (
	"sort"
	"testing"
)

type _ra5a862123Ctx struct {
	v0     *testing.T
	v1     string
	v2     map[string]bool
	v3     []string
	v4     []string
	v5     []string
	v6     string
	v7     int
	defers []func()
	t9     map[string]bool
	t10    []string
}

func (__ractx *_ra5a862123Ctx) _ra5a862123Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Step2() {
	__ractx.v4 = append([]string(nil), __ractx.v3...)
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Step3() {
	sort.Strings(__ractx.v4)
	__ractx.v5 = make([]string, 0, len(__ractx.v2))
}
func (__ractx *_ra5a862123Ctx) _ra5a862123RangeValue5() {
	__ractx.t9 = __ractx.v2
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Step7() {
	__ractx.v5 = append(__ractx.v5, __ractx.v6)
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Loop6() {
	__ractx._ra5a862123Step7()
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Range4() {
	__ractx._ra5a862123RangeValue5()
	for __ractx.v6 = range __ractx.t9 {
		if _ra5a862123RunLoop(1, func() {
			__ractx._ra5a862123Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Step8() {
	sort.Strings(__ractx.v5)
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Cond10() bool {
	return len(__ractx.v5) != len(__ractx.v4)
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Step12() {
	__ractx.v0.Fatalf("%s has %d entries, want %d:\n got = %v\nwant = %v",
		__ractx.v1, len(__ractx.v5), len(__ractx.v4), __ractx.v5, __ractx.v4)
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Then11() {
	__ractx._ra5a862123Step12()
}
func (__ractx *_ra5a862123Ctx) _ra5a862123If9() {
	if __ractx._ra5a862123Cond10() {
		__ractx._ra5a862123Then11()
	}
}
func (__ractx *_ra5a862123Ctx) _ra5a862123RangeValue14() {
	__ractx.t10 = __ractx.v4
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Cond17() bool {
	return __ractx.v5[__ractx.v7] != __ractx.v4[__ractx.v7]
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Step19() {
	__ractx.v0.Fatalf("%s entry %d = %q, want %q:\n got = %v\nwant = %v",
		__ractx.v1, __ractx.v7, __ractx.v5[__ractx.v7], __ractx.v4[__ractx.v7], __ractx.v5, __ractx.v4)
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Then18() {
	__ractx._ra5a862123Step19()
}
func (__ractx *_ra5a862123Ctx) _ra5a862123If16() {
	if __ractx._ra5a862123Cond17() {
		__ractx._ra5a862123Then18()
	}
}
func (__ractx *_ra5a862123Ctx) _ra5a862123Loop15() {
	__ractx._ra5a862123If16()
}
