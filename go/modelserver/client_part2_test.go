package modelserver_test

func (__ractx *_rac2a03279Ctx) _rac2a03279Step7() {
	__ractx.v0.Fatalf("call failed: %v", __ractx.v6)
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Then6() {
	__ractx._rac2a03279Step7()
}
func (__ractx *_rac2a03279Ctx) _rac2a03279If4() {
	if __ractx._rac2a03279Cond5() {
		__ractx._rac2a03279Then6()
	}
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Cond9() bool {
	return __ractx.v5.Text != "done for this round."
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Step11() {
	__ractx.v0.Fatalf("text = %q", __ractx.v5.Text)
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Then10() {
	__ractx._rac2a03279Step11()
}
func (__ractx *_rac2a03279Ctx) _rac2a03279If8() {
	if __ractx._rac2a03279Cond9() {
		__ractx._rac2a03279Then10()
	}
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Cond13() bool {
	return __ractx.v5.Usage.Input != 10 || __ractx.v5.Usage.Output != 5
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Step15() {
	__ractx.v0.Fatalf("usage = %+v, want input=10 output=5", __ractx.v5.Usage)
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Then14() {
	__ractx._rac2a03279Step15()
}
func (__ractx *_rac2a03279Ctx) _rac2a03279If12() {
	if __ractx._rac2a03279Cond13() {
		__ractx._rac2a03279Then14()
	}
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Cond17() bool {
	return __ractx.v5.Replayed
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Step19() {
	__ractx.v0.Fatal("the first call should not be a replay")
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Then18() {
	__ractx._rac2a03279Step19()
}
func (__ractx *_rac2a03279Ctx) _rac2a03279If16() {
	if __ractx._rac2a03279Cond17() {
		__ractx._rac2a03279Then18()
	}
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Step20() {
	__ractx.v3.mu.Lock()
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Step21() {
	__ractx.v7 = __ractx.v3.hits
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Step22() {
	__ractx.v3.mu.Unlock()
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Cond24() bool {
	return __ractx.v7 != 1
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Step26() {
	__ractx.v0.Fatalf("vendor received %d requests, want 1", __ractx.v7)
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Then25() {
	__ractx._rac2a03279Step26()
}
func (__ractx *_rac2a03279Ctx) _rac2a03279If23() {
	if __ractx._rac2a03279Cond24() {
		__ractx._rac2a03279Then25()
	}
}
