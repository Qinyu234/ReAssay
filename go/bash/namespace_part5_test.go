package bash

func (__ractx *_rad41e037fCtx) _rad41e037fIf4() {
	if __ractx._rad41e037fCond5() {
		__ractx._rad41e037fThen6()
	}
}
func (__ractx *_rad41e037fCtx) _rad41e037fCond9() bool {
	return __ractx.v4 != "/"
}
func (__ractx *_rad41e037fCtx) _rad41e037fStep11() {
	__ractx.v0.Fatalf("cwd = %q, want /", __ractx.v4)
}
func (__ractx *_rad41e037fCtx) _rad41e037fThen10() {
	__ractx._rad41e037fStep11()
}
func (__ractx *_rad41e037fCtx) _rad41e037fIf8() {
	if __ractx._rad41e037fCond9() {
		__ractx._rad41e037fThen10()
	}
}
func (__ractx *_rad41e037fCtx) _rad41e037fCond13() bool {
	return __ractx.v3 != "alice/\n/\n"
}
func (__ractx *_rad41e037fCtx) _rad41e037fStep15() {
	__ractx.v0.Fatalf("output = %q", __ractx.v3)
}
func (__ractx *_rad41e037fCtx) _rad41e037fThen14() {
	__ractx._rad41e037fStep15()
}
func (__ractx *_rad41e037fCtx) _rad41e037fIf12() {
	if __ractx._rad41e037fCond13() {
		__ractx._rad41e037fThen14()
	}
}
func (__ractx *_rad41e037fCtx) _rad41e037fStep16() {
	__ractx.v3, __ractx.v4, _, __ractx.v6 = runNamespace(__ractx.v0,
		__ractx.v1, __ractx.v2, __ractx.v2.Path(), "cd /alice ; ls ; pwd")
}
func (__ractx *_rad41e037fCtx) _rad41e037fCond18() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rad41e037fCtx) _rad41e037fStep20() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rad41e037fCtx) _rad41e037fThen19() {
	__ractx._rad41e037fStep20()
}
func (__ractx *_rad41e037fCtx) _rad41e037fIf17() {
	if __ractx._rad41e037fCond18() {
		__ractx._rad41e037fThen19()
	}
}
func (__ractx *_rad41e037fCtx) _rad41e037fCond22() bool {
	return __ractx.v4 != "/alice"
}
func (__ractx *_rad41e037fCtx) _rad41e037fStep24() {
	__ractx.v0.Fatalf("cwd = %q, want /alice", __ractx.v4)
}
func (__ractx *_rad41e037fCtx) _rad41e037fThen23() {
	__ractx._rad41e037fStep24()
}
func (__ractx *_rad41e037fCtx) _rad41e037fIf21() {
	if __ractx._rad41e037fCond22() {
		__ractx._rad41e037fThen23()
	}
}
func (__ractx *_rad41e037fCtx) _rad41e037fCond26() bool {
	return __ractx.v3 != "proj/\n/alice\n"
}
func (__ractx *_rad41e037fCtx) _rad41e037fStep28() {
	__ractx.v0.Fatalf("output = %q", __ractx.v3)
}
func (__ractx *_rad41e037fCtx) _rad41e037fThen27() {
	__ractx._rad41e037fStep28()
}
func (__ractx *_rad41e037fCtx) _rad41e037fIf25() {
	if __ractx._rad41e037fCond26() {
		__ractx._rad41e037fThen27()
	}
}
