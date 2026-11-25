package world

import "testing"

type _raa0e7b0d2Ctx struct {
	v0     *testing.T
	v1     *World
	v2     StateFingerprint
	v3     error
	v4     bool
	v5     bool
	defers []func()
}

func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	writeState(__ractx.v0, __ractx.v1, "hidden/deep/a.txt", "x")
	__ractx.v2, __ractx.v3 = __ractx.v1.ScanFingerprint()
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2Then4() {
	__ractx._raa0e7b0d2Step5()
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2If2() {
	if __ractx._raa0e7b0d2Cond3() {
		__ractx._raa0e7b0d2Then4()
	}
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2Cond7() bool {
	return !__ractx.v4
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2IfInit8() {
	_, __ractx.v4 = __ractx.v2.Paths["hidden/deep/a.txt"]
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2Step10() {
	__ractx.v0.Fatalf("paths are not normalized with /: %v", __ractx.v2.Paths)
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2Then9() {
	__ractx._raa0e7b0d2Step10()
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2If6() {
	__ractx._raa0e7b0d2IfInit8()
	if __ractx._raa0e7b0d2Cond7() {
		__ractx._raa0e7b0d2Then9()
	}
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2Cond12() bool {
	return !__ractx.v5
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2IfInit13() {
	_, __ractx.v5 = __ractx.v2.Paths["hidden/deep/"]
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2Step15() {
	__ractx.v0.Fatalf("directory entries are missing from the fingerprint: %v", __ractx.v2.Paths)
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2Then14() {
	__ractx._raa0e7b0d2Step15()
}
func (__ractx *_raa0e7b0d2Ctx) _raa0e7b0d2If11() {
	__ractx._raa0e7b0d2IfInit13()
	if __ractx._raa0e7b0d2Cond12() {
		__ractx._raa0e7b0d2Then14()
	}
}
func (__ractx *_raa0e7b0d2Ctx) execute() {
	__ractx._raa0e7b0d2Step1()
	__ractx._raa0e7b0d2If2()
	__ractx._raa0e7b0d2If6()
	__ractx._raa0e7b0d2If11()
}

var _raa0e7b0d2Return = &struct{}{}

type _raa0e7b0d2Loop struct {
	id        int
	breakLoop bool
}

func _raa0e7b0d2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
