package filesystem

import (
	"os"
	"path/filepath"
)

func (__ractx *_rada4371d6Ctx) _rada4371d6Cond10() bool {
	return __ractx.v7.Err != nil
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Step12() {
	__ractx.v0.Fatalf("run go: %v", __ractx.v7.Err)
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Then11() {
	__ractx._rada4371d6Step12()
}
func (__ractx *_rada4371d6Ctx) _rada4371d6If9() {
	if __ractx._rada4371d6Cond10() {
		__ractx._rada4371d6Then11()
	}
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Cond14() bool {
	return __ractx.v7.Exit == 0
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Step16() {
	__ractx.v0.Fatalf("should exit non-zero: %s", __ractx.v7.Output)
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Then15() {
	__ractx._rada4371d6Step16()
}
func (__ractx *_rada4371d6Ctx) _rada4371d6If13() {
	if __ractx._rada4371d6Cond14() {
		__ractx._rada4371d6Then15()
	}
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Step17() {
	__ractx.v8, __ractx.v6 = __ractx.v4.Records()
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Cond19() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Step21() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Then20() {
	__ractx._rada4371d6Step21()
}
func (__ractx *_rada4371d6Ctx) _rada4371d6If18() {
	if __ractx._rada4371d6Cond19() {
		__ractx._rada4371d6Then20()
	}
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Cond23() bool {
	return len(__ractx.v8) != 1
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Step25() {
	__ractx.v0.Fatalf("the external program wrote files and then failed; there shou"+
		"ld still be 1 record, got %d", len(__ractx.v8))
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Then24() {
	__ractx._rada4371d6Step25()
}
func (__ractx *_rada4371d6Ctx) _rada4371d6If22() {
	if __ractx._rada4371d6Cond23() {
		__ractx._rada4371d6Then24()
	}
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Cond27() bool {
	return __ractx.v9 != nil
}
func (__ractx *_rada4371d6Ctx) _rada4371d6IfInit28() {
	_, __ractx.v9 = os.Stat(filepath.Join(__ractx.v3.Root(), "out.txt"))
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Step30() {
	__ractx.v0.Fatalf("out.txt should exist: %v", __ractx.v9)
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Then29() {
	__ractx._rada4371d6Step30()
}
func (__ractx *_rada4371d6Ctx) _rada4371d6If26() {
	__ractx._rada4371d6IfInit28()
	if __ractx._rada4371d6Cond27() {
		__ractx._rada4371d6Then29()
	}
}
