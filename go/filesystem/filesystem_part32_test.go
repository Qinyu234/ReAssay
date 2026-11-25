package filesystem

func (__ractx *_raf5dca181Ctx) _raf5dca181Step6() {
	__ractx.v0.Fatalf("cat = %q", __ractx.v2)
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Then5() {
	__ractx._raf5dca181Step6()
}
func (__ractx *_raf5dca181Ctx) _raf5dca181If2() {
	__ractx._raf5dca181IfInit4()
	if __ractx._raf5dca181Cond3() {
		__ractx._raf5dca181Then5()
	}
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Cond8() bool {
	return __ractx.v3 != "a.txt\nd/\n"
}
func (__ractx *_raf5dca181Ctx) _raf5dca181IfInit9() {
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1, "ls").Output
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Step11() {
	__ractx.v0.Fatalf("ls = %q", __ractx.v3)
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Then10() {
	__ractx._raf5dca181Step11()
}
func (__ractx *_raf5dca181Ctx) _raf5dca181If7() {
	__ractx._raf5dca181IfInit9()
	if __ractx._raf5dca181Cond8() {
		__ractx._raf5dca181Then10()
	}
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Cond13() bool {
	return __ractx.v4 != "b.txt\nc.txt\n"
}
func (__ractx *_raf5dca181Ctx) _raf5dca181IfInit14() {
	__ractx.v4 = runScript(__ractx.v0, __ractx.v1, "ls d").Output
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Step16() {
	__ractx.v0.Fatalf("ls d = %q", __ractx.v4)
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Then15() {
	__ractx._raf5dca181Step16()
}
func (__ractx *_raf5dca181Ctx) _raf5dca181If12() {
	__ractx._raf5dca181IfInit14()
	if __ractx._raf5dca181Cond13() {
		__ractx._raf5dca181Then15()
	}
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Cond18() bool {
	return __ractx.v5 != "a.txt:2:two\n"
}
func (__ractx *_raf5dca181Ctx) _raf5dca181IfInit19() {
	__ractx.v5 = runScript(__ractx.v0, __ractx.v1, "grep -n two *.txt").Output
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Step21() {
	__ractx.v0.Fatalf("grep = %q", __ractx.v5)
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Then20() {
	__ractx._raf5dca181Step21()
}
func (__ractx *_raf5dca181Ctx) _raf5dca181If17() {
	__ractx._raf5dca181IfInit19()
	if __ractx._raf5dca181Cond18() {
		__ractx._raf5dca181Then20()
	}
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Cond23() bool {
	return __ractx.v6 != "one\n"
}
func (__ractx *_raf5dca181Ctx) _raf5dca181IfInit24() {
	__ractx.v6 = runScript(__ractx.v0, __ractx.v1, "head -n 1 a.txt").Output
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Step26() {
	__ractx.v0.Fatalf("head = %q", __ractx.v6)
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Then25() {
	__ractx._raf5dca181Step26()
}
