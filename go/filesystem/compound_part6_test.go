package filesystem

import (
	"context"
	"strings"
)

func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1If3() {
	if __ractx._ra6d8c1ae1Cond4() {
		__ractx._ra6d8c1ae1Then5()
	}
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Cond8() bool {
	return !strings.Contains(__ractx.v3.Output, "hi\n")
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Step10() {
	__ractx.v0.Fatalf("output = %q", __ractx.v3.Output)
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Then9() {
	__ractx._ra6d8c1ae1Step10()
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1If7() {
	if __ractx._ra6d8c1ae1Cond8() {
		__ractx._ra6d8c1ae1Then9()
	}
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Cond12() bool {
	return !strings.HasSuffix(strings.TrimSpace(__ractx.v3.Output), "/alice/proj")
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Step14() {
	__ractx.v0.Fatalf("pwd after the subshell = %q", __ractx.v3.Output)
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Then13() {
	__ractx._ra6d8c1ae1Step14()
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1If11() {
	if __ractx._ra6d8c1ae1Cond12() {
		__ractx._ra6d8c1ae1Then13()
	}
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Step15() {
	runScript(__ractx.v0, __ractx.v1, "( cd sub && echo done > y.txt )")
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Cond17() bool {
	return __ractx.v5 != nil || __ractx.v4 != "done\n"
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1IfInit18() {
	__ractx.v4, __ractx.v5 = __ractx.v2.Read("sub/y.txt")
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Step20() {
	__ractx.v0.Fatalf("sub/y.txt = %q, %v", __ractx.v4, __ractx.v5)
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Then19() {
	__ractx._ra6d8c1ae1Step20()
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1If16() {
	__ractx._ra6d8c1ae1IfInit18()
	if __ractx._ra6d8c1ae1Cond17() {
		__ractx._ra6d8c1ae1Then19()
	}
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Step21() {
	__ractx.v3 = __ractx.v1.Run(context.Background(), "( cd sub && cat missing.txt ) ; pwd", "")
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Cond23() bool {
	return __ractx.v3.Cwd != "/alice/proj"
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Step25() {
	__ractx.v0.Fatalf("cwd after a failing subshell = %q", __ractx.v3.Cwd)
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Then24() {
	__ractx._ra6d8c1ae1Step25()
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1If22() {
	if __ractx._ra6d8c1ae1Cond23() {
		__ractx._ra6d8c1ae1Then24()
	}
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Cond27() bool {
	return !strings.HasSuffix(strings.TrimSpace(__ractx.v3.Output), "/alice/proj")
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Step29() {
	__ractx.v0.Fatalf("pwd = %q", __ractx.v3.Output)
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Then28() {
	__ractx._ra6d8c1ae1Step29()
}
