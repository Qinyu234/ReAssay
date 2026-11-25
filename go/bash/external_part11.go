package bash

import (
	"os"
	"path/filepath"
	"reassay/world"
	"strings"
)

type _ra894a20f2Ctx struct {
	v0     *world.World
	v1     []string
	t2     []string
	v3     string
	v4     error
	v5     map[string]string
	v6     string
	v7     string
	v8     string
	v9     bool
	v10    []string
	v11    string
	v12    string
	v13    bool
	v14    bool
	v15    string
	v16    string
	defers []func()
	t18    []string
	t19    []string
	t20    map[string]string
}

func (__ractx *_ra894a20f2Ctx) _ra894a20f2Step1() {
	__ractx.v3 = filepath.Join(__ractx.v0.State(), "tmp")
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2IfInit4() {
	__ractx.v4 = os.MkdirAll(__ractx.v3, 0o755)
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Step6() {
	__ractx.v3 = ""
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Then5() {
	__ractx._ra894a20f2Step6()
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2If2() {
	__ractx._ra894a20f2IfInit4()
	if __ractx._ra894a20f2Cond3() {
		__ractx._ra894a20f2Then5()
	}
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Step7() {
	__ractx.v5 = map[string]string{}
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Cond9() bool {
	return __ractx.v3 != ""
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Step11() {
	__ractx.v5["TMP"], __ractx.v5["TEMP"], __ractx.v5["TMPDIR"] = __ractx.v3, __ractx.v3, __ractx.v3
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Then10() {
	__ractx._ra894a20f2Step11()
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2If8() {
	if __ractx._ra894a20f2Cond9() {
		__ractx._ra894a20f2Then10()
	}
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2RangeValue13() {
	__ractx.t18 = __ractx.v1
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Step15() {
	__ractx.v7, __ractx.v8, __ractx.v9 = strings.Cut(__ractx.v6, "=")
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Cond17() bool {
	return __ractx.v9
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Step19() {
	__ractx.v5[__ractx.v7] = __ractx.v8
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Then18() {
	__ractx._ra894a20f2Step19()
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2If16() {
	if __ractx._ra894a20f2Cond17() {
		__ractx._ra894a20f2Then18()
	}
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Loop14() {
	__ractx._ra894a20f2Step15()
	__ractx._ra894a20f2If16()
}
