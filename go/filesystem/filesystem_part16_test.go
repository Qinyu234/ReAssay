package filesystem

import "context"

func (__ractx *_raa96f52eeCtx) _raa96f52eeStep6() {
	__ractx.v0.Fatalf("cd .. at the mount point should reach /alice, cwd = %q", __ractx.v2.Cwd)
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeThen5() {
	__ractx._raa96f52eeStep6()
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeIf3() {
	if __ractx._raa96f52eeCond4() {
		__ractx._raa96f52eeThen5()
	}
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeStep7() {
	__ractx.v2 = runScript(__ractx.v0, __ractx.v1, "cd / ; cd ..")
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeCond9() bool {
	return __ractx.v2.Cwd != "/"
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeStep11() {
	__ractx.v0.Fatalf("cd .. at the virtual root should stay at /, cwd = %q", __ractx.v2.Cwd)
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeThen10() {
	__ractx._raa96f52eeStep11()
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeIf8() {
	if __ractx._raa96f52eeCond9() {
		__ractx._raa96f52eeThen10()
	}
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeCond13() bool {
	return __ractx.v2.Err == nil
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeIfInit14() {
	__ractx.v2 = __ractx.v1.Run(context.Background(), "cd /etc", "")
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeStep16() {
	__ractx.v0.Fatal("cd outside the mount was accepted")
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeThen15() {
	__ractx._raa96f52eeStep16()
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeIf12() {
	__ractx._raa96f52eeIfInit14()
	if __ractx._raa96f52eeCond13() {
		__ractx._raa96f52eeThen15()
	}
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeCond18() bool {
	return __ractx.v2.Err == nil
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeIfInit19() {
	__ractx.v2 = __ractx.v1.Run(context.Background(), "cd nope", "")
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeStep21() {
	__ractx.v0.Fatal("cd to a missing directory was accepted")
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeThen20() {
	__ractx._raa96f52eeStep21()
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeIf17() {
	__ractx._raa96f52eeIfInit19()
	if __ractx._raa96f52eeCond18() {
		__ractx._raa96f52eeThen20()
	}
}
func (__ractx *_raa96f52eeCtx) execute() {
	__ractx._raa96f52eeStep1()
	__ractx._raa96f52eeStep2()
	__ractx._raa96f52eeIf3()
	__ractx._raa96f52eeStep7()
	__ractx._raa96f52eeIf8()
	__ractx._raa96f52eeIf12()
	__ractx._raa96f52eeIf17()
}

var _raa96f52eeReturn = &struct{}{}

type _raa96f52eeLoop struct {
	id        int
	breakLoop bool
}
