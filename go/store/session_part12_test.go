package store

import "errors"

func (__ractx *_raf70f58b2Ctx) _raf70f58b2Cond13() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2IfInit14() {
	__ractx.v5 = __ractx.v2.Kill("kill")
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Then15() {
	__ractx._raf70f58b2Step16()
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2If12() {
	__ractx._raf70f58b2IfInit14()
	if __ractx._raf70f58b2Cond13() {
		__ractx._raf70f58b2Then15()
	}
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Cond18() bool {
	return !errors.Is(__ractx.v6, ErrKilled)
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2IfInit19() {
	__ractx.v6 = __ractx.v1.Append(__ractx.v2, Event{Role: "user", Content: "continue"})
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Step21() {
	__ractx.v0.Fatalf("Store.Append on a killed session returned error = %v, want ErrKilled", __ractx.v6)
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Then20() {
	__ractx._raf70f58b2Step21()
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2If17() {
	__ractx._raf70f58b2IfInit19()
	if __ractx._raf70f58b2Cond18() {
		__ractx._raf70f58b2Then20()
	}
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Cond23() bool {
	return !errors.Is(__ractx.v7, ErrKilled)
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2IfInit24() {
	__ractx.v7 = __ractx.v4.Append(Event{Role: "user", Content: "another connection"})
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Step26() {
	__ractx.v0.Fatalf("Append via the stale handle returned error = %v, want ErrKilled", __ractx.v7)
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Then25() {
	__ractx._raf70f58b2Step26()
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2If22() {
	__ractx._raf70f58b2IfInit24()
	if __ractx._raf70f58b2Cond23() {
		__ractx._raf70f58b2Then25()
	}
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Cond28() bool {
	return !errors.Is(__ractx.v8, ErrKilled)
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2IfInit29() {
	__ractx.v8 = __ractx.v4.Kill("another connection kills")
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Step31() {
	__ractx.v0.Fatalf("Kill via the stale handle returned error = %v, want ErrKilled", __ractx.v8)
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Then30() {
	__ractx._raf70f58b2Step31()
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2If27() {
	__ractx._raf70f58b2IfInit29()
	if __ractx._raf70f58b2Cond28() {
		__ractx._raf70f58b2Then30()
	}
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Step32() {
	__ractx.v9, __ractx.v3 = __ractx.v1.Load(__ractx.v2.ID())
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Cond34() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Step36() {
	__ractx.v0.Fatal(__ractx.v3)
}
