package bash

import (
	"fmt"
	"strings"
)

type _rac4e8dc35Ctx struct {
	v0     []string
	v1     bool
	t2     *step
	t3     error
	v4     string
	v5     uint64
	v6     string
	v7     bool
	v8     int
	v9     string
	v10    string
	v11    uint64
	v12    error
	defers []func()
}

func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Step1() {
	__ractx.v4 = "head"
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Cond3() bool {
	return __ractx.v1
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Step5() {
	__ractx.v4 = "tail"
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Then4() {
	__ractx._rac4e8dc35Step5()
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35If2() {
	if __ractx._rac4e8dc35Cond3() {
		__ractx._rac4e8dc35Then4()
	}
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Step6() {
	__ractx.v5 = uint64(10)
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Step7() {
	__ractx.v7 = false
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Init9() {
	__ractx.v8 = 0
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Cond10() bool {
	return __ractx.v8 < len(__ractx.v0)
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Step12() {
	__ractx.v9 = __ractx.v0[__ractx.v8]
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Cond14() bool {
	return strings.HasPrefix(__ractx.v9, "-") && __ractx.v9 != "-"
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Step16() {
	__ractx.v10 = __ractx.v9[1:]
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Cond18() bool {
	return __ractx.v10 == "n"
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Step20() {
	__ractx.v8++
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Cond22() bool {
	return __ractx.v8 >= len(__ractx.v0)
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Then23() {
	{
		__ractx.t2, __ractx.t3 = nil, fmt.Errorf("%s -n needs a number", __ractx.v4)
		panic(_rac4e8dc35Return)
	}
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35If21() {
	if __ractx._rac4e8dc35Cond22() {
		__ractx._rac4e8dc35Then23()
	}
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Step24() {
	__ractx.v10 = __ractx.v0[__ractx.v8]
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Then19() {
	__ractx._rac4e8dc35Step20()
	__ractx._rac4e8dc35If21()
	__ractx._rac4e8dc35Step24()
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35If17() {
	if __ractx._rac4e8dc35Cond18() {
		__ractx._rac4e8dc35Then19()
	}
}
