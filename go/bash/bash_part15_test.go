package bash

func (__ractx *_racc903eb9Ctx) _racc903eb9IfInit8() {
	__ractx.v3 = __ractx.v1.CreateDir("a")
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Step10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Then9() {
	__ractx._racc903eb9Step10()
}
func (__ractx *_racc903eb9Ctx) _racc903eb9If6() {
	__ractx._racc903eb9IfInit8()
	if __ractx._racc903eb9Cond7() {
		__ractx._racc903eb9Then9()
	}
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Cond12() bool {
	return __ractx.v4 != nil
}
func (__ractx *_racc903eb9Ctx) _racc903eb9IfInit13() {
	__ractx.v4 = __ractx.v1.WriteBytes("src", []byte("x"))
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Step15() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Then14() {
	__ractx._racc903eb9Step15()
}
func (__ractx *_racc903eb9Ctx) _racc903eb9If11() {
	__ractx._racc903eb9IfInit13()
	if __ractx._racc903eb9Cond12() {
		__ractx._racc903eb9Then14()
	}
}
func (__ractx *_racc903eb9Ctx) _racc903eb9RangeValue17() {
	__ractx.t13 = []string{"touch a/b", "cp src a/dst", "mv src a/moved"}
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Step19() {
	__ractx.v6, __ractx.v7, __ractx.v8 = runOne(__ractx.v0, __ractx.v1, __ractx.v5)
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Cond21() bool {
	return __ractx.v8 != nil || __ractx.v6 != 0
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Step23() {
	__ractx.v0.Fatalf("%s: exit = %d, err = %v", __ractx.v5, __ractx.v6, __ractx.v8)
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Then22() {
	__ractx._racc903eb9Step23()
}
func (__ractx *_racc903eb9Ctx) _racc903eb9If20() {
	if __ractx._racc903eb9Cond21() {
		__ractx._racc903eb9Then22()
	}
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Cond25() bool {
	return len(__ractx.v7) != 1
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Step27() {
	__ractx.v0.Fatalf("%s: pairs = %v", __ractx.v5, __ractx.v7)
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Then26() {
	__ractx._racc903eb9Step27()
}
func (__ractx *_racc903eb9Ctx) _racc903eb9If24() {
	if __ractx._racc903eb9Cond25() {
		__ractx._racc903eb9Then26()
	}
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Loop18() {
	__ractx._racc903eb9Step19()
	__ractx._racc903eb9If20()
	__ractx._racc903eb9If24()
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Range16() {
	__ractx._racc903eb9RangeValue17()
	for _, __ractx.v5 = range __ractx.t13 {
		if _racc903eb9RunLoop(1, func() {
			__ractx._racc903eb9Loop18()
		}) {
			return
		}
	}
}
