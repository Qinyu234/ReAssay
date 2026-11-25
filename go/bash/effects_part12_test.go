package bash

import "strings"

func (__ractx *_rac2a90b18Ctx) _rac2a90b18Step1() {
	__ractx.v1 = resourceState{valid: true, head: "old", dirty: " M a.txt\n"}
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18Step2() {
	__ractx.v2 = resourceState{valid: true, head: "new", dirty: " M a.txt\n"}
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18Step3() {
	__ractx.v3 = effectFor("git", []string{"git", "commit", "-m", "x"}, "sub", __ractx.v1, __ractx.v2)
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18Cond5() bool {
	return len(__ractx.v3) != 1
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18Step7() {
	__ractx.v0.Fatalf("effects = %+v", __ractx.v3)
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18Then6() {
	__ractx._rac2a90b18Step7()
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18If4() {
	if __ractx._rac2a90b18Cond5() {
		__ractx._rac2a90b18Then6()
	}
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18Cond9() bool {
	return !strings.Contains(__ractx.v3[0].Why, "reset --hard")
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18Step11() {
	__ractx.v0.Fatalf("Why = %q, must warn that reset --hard discards uncommitted changes", __ractx.v3[0].Why)
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18Then10() {
	__ractx._rac2a90b18Step11()
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18If8() {
	if __ractx._rac2a90b18Cond9() {
		__ractx._rac2a90b18Then10()
	}
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18Cond13() bool {
	return !strings.Contains(__ractx.v3[0].Compensation, "sub")
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18Step15() {
	__ractx.v0.Fatalf("Compensation = %q, should include the view path", __ractx.v3[0].Compensation)
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18Then14() {
	__ractx._rac2a90b18Step15()
}
func (__ractx *_rac2a90b18Ctx) _rac2a90b18If12() {
	if __ractx._rac2a90b18Cond13() {
		__ractx._rac2a90b18Then14()
	}
}
func (__ractx *_rac2a90b18Ctx) execute() {
	__ractx._rac2a90b18Step1()
	__ractx._rac2a90b18Step2()
	__ractx._rac2a90b18Step3()
	__ractx._rac2a90b18If4()
	__ractx._rac2a90b18If8()
	__ractx._rac2a90b18If12()
}

var _rac2a90b18Return = &struct{}{}

type _rac2a90b18Loop struct {
	id        int
	breakLoop bool
}

func _rac2a90b18RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac2a90b18RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac2a90b18Return {
		panic(value)
	}
}
func _rac2a90b18RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac2a90b18RecoverLoop(id, recover())
	}()
	fn()
	return
}
