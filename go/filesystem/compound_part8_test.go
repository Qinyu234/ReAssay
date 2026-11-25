package filesystem

import (
	"context"
	"strings"
)

func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Step2() {
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1, "mkdir -p sub && { cd sub; echo hi > f.txt; } && pwd")
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Cond4() bool {
	return __ractx.v3.Cwd != "/alice/proj/sub"
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Step6() {
	__ractx.v0.Fatalf("cwd = %q, want /alice/proj/sub", __ractx.v3.Cwd)
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Then5() {
	__ractx._ra7fc019e6Step6()
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6If3() {
	if __ractx._ra7fc019e6Cond4() {
		__ractx._ra7fc019e6Then5()
	}
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Cond8() bool {
	return __ractx.v5 != nil || __ractx.v4 != "hi\n"
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6IfInit9() {
	__ractx.v4, __ractx.v5 = __ractx.v2.Read("sub/f.txt")
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Step11() {
	__ractx.v0.Fatalf("sub/f.txt = %q, %v", __ractx.v4, __ractx.v5)
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Then10() {
	__ractx._ra7fc019e6Step11()
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6If7() {
	__ractx._ra7fc019e6IfInit9()
	if __ractx._ra7fc019e6Cond8() {
		__ractx._ra7fc019e6Then10()
	}
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Cond13() bool {
	return !strings.HasSuffix(strings.TrimSpace(__ractx.v3.Output), "/alice/proj/sub")
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Step15() {
	__ractx.v0.Fatalf("pwd = %q", __ractx.v3.Output)
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Then14() {
	__ractx._ra7fc019e6Step15()
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6If12() {
	if __ractx._ra7fc019e6Cond13() {
		__ractx._ra7fc019e6Then14()
	}
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Step16() {
	__ractx.v3 = __ractx.v1.Run(context.Background(), "mkdir -p d && { cd d; cat missing.txt; } ; pwd", "")
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Cond18() bool {
	return __ractx.v3.Cwd != "/alice/proj/d"
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Step20() {
	__ractx.v0.Fatalf("cwd = %q, want /alice/proj/d", __ractx.v3.Cwd)
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Then19() {
	__ractx._ra7fc019e6Step20()
}
func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6If17() {
	if __ractx._ra7fc019e6Cond18() {
		__ractx._ra7fc019e6Then19()
	}
}
func (__ractx *_ra7fc019e6Ctx) execute() {
	__ractx._ra7fc019e6Step1()
	__ractx._ra7fc019e6Step2()
	__ractx._ra7fc019e6If3()
	__ractx._ra7fc019e6If7()
	__ractx._ra7fc019e6If12()
	__ractx._ra7fc019e6Step16()
	__ractx._ra7fc019e6If17()
}

var _ra7fc019e6Return = &struct{}{}

type _ra7fc019e6Loop struct {
	id        int
	breakLoop bool
}
