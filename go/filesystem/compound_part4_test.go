package filesystem

import "context"

func (__ractx *_raec3de35dCtx) _raec3de35dStep1() {
	__ractx.v1, __ractx.v2, _ = newManager(__ractx.v0, nil)
}
func (__ractx *_raec3de35dCtx) _raec3de35dStep2() {
	__ractx.v3 = __ractx.v1.Run(context.Background(), "! ( cat missing.txt ) && echo yes > yes.txt", "")
}
func (__ractx *_raec3de35dCtx) _raec3de35dCond4() bool {
	return __ractx.v3.Exit != 0
}
func (__ractx *_raec3de35dCtx) _raec3de35dStep6() {
	__ractx.v0.Fatalf("exit = %d, err = %v", __ractx.v3.Exit, __ractx.v3.Err)
}
func (__ractx *_raec3de35dCtx) _raec3de35dThen5() {
	__ractx._raec3de35dStep6()
}
func (__ractx *_raec3de35dCtx) _raec3de35dIf3() {
	if __ractx._raec3de35dCond4() {
		__ractx._raec3de35dThen5()
	}
}
func (__ractx *_raec3de35dCtx) _raec3de35dCond8() bool {
	return __ractx.v5 != nil || __ractx.v4 != "yes\n"
}
func (__ractx *_raec3de35dCtx) _raec3de35dIfInit9() {
	__ractx.v4, __ractx.v5 = __ractx.v2.Read("yes.txt")
}
func (__ractx *_raec3de35dCtx) _raec3de35dStep11() {
	__ractx.v0.Fatalf("yes.txt = %q, %v", __ractx.v4, __ractx.v5)
}
func (__ractx *_raec3de35dCtx) _raec3de35dThen10() {
	__ractx._raec3de35dStep11()
}
func (__ractx *_raec3de35dCtx) _raec3de35dIf7() {
	__ractx._raec3de35dIfInit9()
	if __ractx._raec3de35dCond8() {
		__ractx._raec3de35dThen10()
	}
}
func (__ractx *_raec3de35dCtx) _raec3de35dStep12() {
	__ractx.v3 = __ractx.v1.Run(context.Background(), "! ( mkdir d ) && echo no > no.txt", "")
}
func (__ractx *_raec3de35dCtx) _raec3de35dCond14() bool {
	return __ractx.v3.Exit == 0
}
func (__ractx *_raec3de35dCtx) _raec3de35dStep16() {
	__ractx.v0.Fatalf("negated succeed should fail the call, exit = %d", __ractx.v3.Exit)
}
func (__ractx *_raec3de35dCtx) _raec3de35dThen15() {
	__ractx._raec3de35dStep16()
}
func (__ractx *_raec3de35dCtx) _raec3de35dIf13() {
	if __ractx._raec3de35dCond14() {
		__ractx._raec3de35dThen15()
	}
}
func (__ractx *_raec3de35dCtx) _raec3de35dCond18() bool {
	return __ractx.v6
}
func (__ractx *_raec3de35dCtx) _raec3de35dIfInit19() {
	__ractx.v6, _ = __ractx.v2.ExistsFile("no.txt")
}
func (__ractx *_raec3de35dCtx) _raec3de35dStep21() {
	__ractx.v0.Fatal("&& ran after a negated group succeeded")
}
func (__ractx *_raec3de35dCtx) _raec3de35dThen20() {
	__ractx._raec3de35dStep21()
}
func (__ractx *_raec3de35dCtx) _raec3de35dIf17() {
	__ractx._raec3de35dIfInit19()
	if __ractx._raec3de35dCond18() {
		__ractx._raec3de35dThen20()
	}
}
func (__ractx *_raec3de35dCtx) execute() {
	__ractx._raec3de35dStep1()
	__ractx._raec3de35dStep2()
	__ractx._raec3de35dIf3()
	__ractx._raec3de35dIf7()
	__ractx._raec3de35dStep12()
	__ractx._raec3de35dIf13()
	__ractx._raec3de35dIf17()
}
