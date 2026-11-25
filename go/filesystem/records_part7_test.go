package filesystem

func (__ractx *_ra4818249eCtx) _ra4818249eCond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra4818249eCtx) _ra4818249eStep11() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra4818249eCtx) _ra4818249eThen10() {
	__ractx._ra4818249eStep11()
}
func (__ractx *_ra4818249eCtx) _ra4818249eIf8() {
	if __ractx._ra4818249eCond9() {
		__ractx._ra4818249eThen10()
	}
}
func (__ractx *_ra4818249eCtx) _ra4818249eCond13() bool {
	return __ractx.v5 != "a\n"
}
func (__ractx *_ra4818249eCtx) _ra4818249eStep15() {
	__ractx.v0.Fatalf("after partial execution f.txt = %q, want rollback to %q", __ractx.v5, "a\n")
}
func (__ractx *_ra4818249eCtx) _ra4818249eThen14() {
	__ractx._ra4818249eStep15()
}
func (__ractx *_ra4818249eCtx) _ra4818249eIf12() {
	if __ractx._ra4818249eCond13() {
		__ractx._ra4818249eThen14()
	}
}
func (__ractx *_ra4818249eCtx) _ra4818249eStep16() {
	__ractx.v7, __ractx.v6 = __ractx.v3.Records()
}
func (__ractx *_ra4818249eCtx) _ra4818249eCond18() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra4818249eCtx) _ra4818249eStep20() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra4818249eCtx) _ra4818249eThen19() {
	__ractx._ra4818249eStep20()
}
func (__ractx *_ra4818249eCtx) _ra4818249eIf17() {
	if __ractx._ra4818249eCond18() {
		__ractx._ra4818249eThen19()
	}
}
func (__ractx *_ra4818249eCtx) _ra4818249eCond22() bool {
	return len(__ractx.v7) != 0
}
func (__ractx *_ra4818249eCtx) _ra4818249eStep24() {
	__ractx.v0.Fatalf("still wrote %d records after a partial-execution failure", len(__ractx.v7))
}
func (__ractx *_ra4818249eCtx) _ra4818249eThen23() {
	__ractx._ra4818249eStep24()
}
func (__ractx *_ra4818249eCtx) _ra4818249eIf21() {
	if __ractx._ra4818249eCond22() {
		__ractx._ra4818249eThen23()
	}
}
func (__ractx *_ra4818249eCtx) _ra4818249eCond26() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra4818249eCtx) _ra4818249eIfInit27() {
	_, __ractx.v8, __ractx.v9 = __ractx.v3.Interrupted()
}
func (__ractx *_ra4818249eCtx) _ra4818249eStep29() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_ra4818249eCtx) _ra4818249eThen28() {
	__ractx._ra4818249eStep29()
}
func (__ractx *_ra4818249eCtx) _ra4818249eIf25() {
	__ractx._ra4818249eIfInit27()
	if __ractx._ra4818249eCond26() {
		__ractx._ra4818249eThen28()
		return
	} else {
		__ractx._ra4818249eElse30()
	}
}
