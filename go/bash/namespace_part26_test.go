package bash

import "reassay/world"

func (__ractx *_rad65fe257Ctx) _rad65fe257Step1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Then4() {
	__ractx._rad65fe257Step5()
}
func (__ractx *_rad65fe257Ctx) _rad65fe257If2() {
	if __ractx._rad65fe257Cond3() {
		__ractx._rad65fe257Then4()
	}
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Step6() {
	__ractx.v3 = testMount()
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Cond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rad65fe257Ctx) _rad65fe257IfInit9() {
	__ractx.v4 = __ractx.v1.WriteBytes("a.txt", []byte("x"))
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Then10() {
	__ractx._rad65fe257Step11()
}
func (__ractx *_rad65fe257Ctx) _rad65fe257If7() {
	__ractx._rad65fe257IfInit9()
	if __ractx._rad65fe257Cond8() {
		__ractx._rad65fe257Then10()
	}
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Step12() {
	__ractx.v5, __ractx.v6, __ractx.v7, __ractx.v2 = runNamespace(__ractx.v0,
		__ractx.v1, __ractx.v3, __ractx.v3.Path()+"/sub", "cd")
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Step13() {
	_ = __ractx.v5
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Cond15() bool {
	return __ractx.v2 != nil || __ractx.v7 != 0
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Step17() {
	__ractx.v0.Fatalf("cd: code=%d err=%v", __ractx.v7, __ractx.v2)
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Then16() {
	__ractx._rad65fe257Step17()
}
func (__ractx *_rad65fe257Ctx) _rad65fe257If14() {
	if __ractx._rad65fe257Cond15() {
		__ractx._rad65fe257Then16()
	}
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Cond19() bool {
	return __ractx.v6 != __ractx.v3.Path()
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Step21() {
	__ractx.v0.Fatalf("cwd after cd = %q, should be %q", __ractx.v6, __ractx.v3.Path())
}
func (__ractx *_rad65fe257Ctx) _rad65fe257Then20() {
	__ractx._rad65fe257Step21()
}
func (__ractx *_rad65fe257Ctx) _rad65fe257If18() {
	if __ractx._rad65fe257Cond19() {
		__ractx._rad65fe257Then20()
	}
}
func (__ractx *_rad65fe257Ctx) execute() {
	__ractx._rad65fe257Step1()
	__ractx._rad65fe257If2()
	__ractx._rad65fe257Step6()
	__ractx._rad65fe257If7()
	__ractx._rad65fe257Step12()
	__ractx._rad65fe257Step13()
	__ractx._rad65fe257If14()
	__ractx._rad65fe257If18()
}
