package auth_test

import "reassay/auth"

func (__ractx *_ra30d03f1fCtx) _ra30d03f1fStep20() {
	__ractx.v5 = grant(__ractx.v0, auth.Options{Write: []string{"**"}, MaxBytes: 0})
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fCond22() bool {
	return __ractx.v6 == nil
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIfInit23() {
	__ractx.v6 = __ractx.v5.AllowsWrite("a.txt")
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fStep25() {
	__ractx.v0.Fatal("writes must not be allowed when MaxBytes=0")
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fThen24() {
	__ractx._ra30d03f1fStep25()
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIf21() {
	__ractx._ra30d03f1fIfInit23()
	if __ractx._ra30d03f1fCond22() {
		__ractx._ra30d03f1fThen24()
	}
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fStep26() {
	__ractx.v7 = grant(__ractx.v0, auth.Options{Write: []string{"**"}, Exec: []string{"git"}, MaxBytes: -1, MaxAtoms: -1})
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fCond28() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIfInit29() {
	__ractx.v8 = __ractx.v7.AllowsWrite("a.txt")
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fStep31() {
	__ractx.v0.Fatalf("MaxBytes=-1 should allow writes: %v", __ractx.v8)
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fThen30() {
	__ractx._ra30d03f1fStep31()
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIf27() {
	__ractx._ra30d03f1fIfInit29()
	if __ractx._ra30d03f1fCond28() {
		__ractx._ra30d03f1fThen30()
	}
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fCond33() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIfInit34() {
	__ractx.v9 = __ractx.v7.AllowsExec("git")
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fStep36() {
	__ractx.v0.Fatalf("MaxAtoms=-1 should allow exec: %v", __ractx.v9)
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fThen35() {
	__ractx._ra30d03f1fStep36()
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIf32() {
	__ractx._ra30d03f1fIfInit34()
	if __ractx._ra30d03f1fCond33() {
		__ractx._ra30d03f1fThen35()
	}
}
func (__ractx *_ra30d03f1fCtx) execute() {
	{
		__ractx.v1 = *new(auth.Rights)
	}
	__ractx._ra30d03f1fIf1()
	__ractx._ra30d03f1fIf6()
	__ractx._ra30d03f1fIf11()
	__ractx._ra30d03f1fIf16()
	__ractx._ra30d03f1fStep20()
	__ractx._ra30d03f1fIf21()
	__ractx._ra30d03f1fStep26()
	__ractx._ra30d03f1fIf27()
	__ractx._ra30d03f1fIf32()
}

var _ra30d03f1fReturn = &struct{}{}

type _ra30d03f1fLoop struct {
	id        int
	breakLoop bool
}
