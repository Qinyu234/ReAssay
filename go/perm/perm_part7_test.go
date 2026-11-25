package perm

func (__ractx *_rac148807eCtx) _rac148807eIf2() {
	__ractx._rac148807eIfInit4()
	if __ractx._rac148807eCond3() {
		__ractx._rac148807eThen5()
	}
}
func (__ractx *_rac148807eCtx) _rac148807eCond8() bool {
	return __ractx.v3 == nil
}
func (__ractx *_rac148807eCtx) _rac148807eIfInit9() {
	__ractx.v3 = __ractx.v1.Allows(KindWrite, Scope{})
}
func (__ractx *_rac148807eCtx) _rac148807eStep11() {
	__ractx.v0.Fatal("a read-only capability should not allow the write kind")
}
func (__ractx *_rac148807eCtx) _rac148807eThen10() {
	__ractx._rac148807eStep11()
}
func (__ractx *_rac148807eCtx) _rac148807eIf7() {
	__ractx._rac148807eIfInit9()
	if __ractx._rac148807eCond8() {
		__ractx._rac148807eThen10()
	}
}
func (__ractx *_rac148807eCtx) _rac148807eCond13() bool {
	return __ractx.v4 == nil
}
func (__ractx *_rac148807eCtx) _rac148807eIfInit14() {
	__ractx.v4 = __ractx.v1.Allows(KindExecute, Scope{})
}
func (__ractx *_rac148807eCtx) _rac148807eStep16() {
	__ractx.v0.Fatal("a read-only capability should not allow the execute kind")
}
func (__ractx *_rac148807eCtx) _rac148807eThen15() {
	__ractx._rac148807eStep16()
}
func (__ractx *_rac148807eCtx) _rac148807eIf12() {
	__ractx._rac148807eIfInit14()
	if __ractx._rac148807eCond13() {
		__ractx._rac148807eThen15()
	}
}
func (__ractx *_rac148807eCtx) _rac148807eCond18() bool {
	return __ractx.v5 == nil
}
func (__ractx *_rac148807eCtx) _rac148807eIfInit19() {
	__ractx.v5 = __ractx.v1.Allows(KindDelegate, Scope{})
}
func (__ractx *_rac148807eCtx) _rac148807eStep21() {
	__ractx.v0.Fatal("a read-only capability should not allow the delegate kind")
}
func (__ractx *_rac148807eCtx) _rac148807eThen20() {
	__ractx._rac148807eStep21()
}
func (__ractx *_rac148807eCtx) _rac148807eIf17() {
	__ractx._rac148807eIfInit19()
	if __ractx._rac148807eCond18() {
		__ractx._rac148807eThen20()
	}
}
func (__ractx *_rac148807eCtx) _rac148807eCond23() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rac148807eCtx) _rac148807eIfInit24() {
	__ractx.v6 = __ractx.v1.AllowsRead("notes.txt")
}
func (__ractx *_rac148807eCtx) _rac148807eStep26() {
	__ractx.v0.Fatalf("AllowsRead: %v", __ractx.v6)
}
func (__ractx *_rac148807eCtx) _rac148807eThen25() {
	__ractx._rac148807eStep26()
}
func (__ractx *_rac148807eCtx) _rac148807eIf22() {
	__ractx._rac148807eIfInit24()
	if __ractx._rac148807eCond23() {
		__ractx._rac148807eThen25()
	}
}
