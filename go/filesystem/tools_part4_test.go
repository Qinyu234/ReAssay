package filesystem

func (__ractx *_rafca02ff6Ctx) _rafca02ff6Cond4() bool {
	return __ractx.v4.Err != nil
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6Step6() {
	__ractx.v0.Fatalf("write: %v", __ractx.v4.Err)
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6Then5() {
	__ractx._rafca02ff6Step6()
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6If3() {
	if __ractx._rafca02ff6Cond4() {
		__ractx._rafca02ff6Then5()
	}
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6Cond8() bool {
	return __ractx.v5 != "new"
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6IfInit9() {
	__ractx.v5, _ = __ractx.v2.Read("a.txt")
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6Step11() {
	__ractx.v0.Fatalf("content = %q", __ractx.v5)
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6Then10() {
	__ractx._rafca02ff6Step11()
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6If7() {
	__ractx._rafca02ff6IfInit9()
	if __ractx._rafca02ff6Cond8() {
		__ractx._rafca02ff6Then10()
	}
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6Cond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6IfInit14() {
	_, __ractx.v6 = __ractx.v3.Undo(__ractx.v2)
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6Step16() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v6)
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6Then15() {
	__ractx._rafca02ff6Step16()
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6If12() {
	__ractx._rafca02ff6IfInit14()
	if __ractx._rafca02ff6Cond13() {
		__ractx._rafca02ff6Then15()
	}
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6Cond18() bool {
	return __ractx.v7 != "old"
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6IfInit19() {
	__ractx.v7, _ = __ractx.v2.Read("a.txt")
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6Step21() {
	__ractx.v0.Fatalf("content after undo = %q", __ractx.v7)
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6Then20() {
	__ractx._rafca02ff6Step21()
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6If17() {
	__ractx._rafca02ff6IfInit19()
	if __ractx._rafca02ff6Cond18() {
		__ractx._rafca02ff6Then20()
	}
}
func (__ractx *_rafca02ff6Ctx) execute() {
	__ractx._rafca02ff6Step1()
	__ractx._rafca02ff6Step2()
	__ractx._rafca02ff6If3()
	__ractx._rafca02ff6If7()
	__ractx._rafca02ff6If12()
	__ractx._rafca02ff6If17()
}

var _rafca02ff6Return = &struct{}{}
