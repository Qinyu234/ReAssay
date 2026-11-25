package store

import "errors"

func (__ractx *_raa737b316Ctx) _raa737b316Cond28() bool {
	return __ractx.v7 != 1
}
func (__ractx *_raa737b316Ctx) _raa737b316Step30() {
	__ractx.v0.Fatalf("%d sessions remain in the database after the rejection, want"+
		" 1 (no half-created sessions)", __ractx.v7)
}
func (__ractx *_raa737b316Ctx) _raa737b316Then29() {
	__ractx._raa737b316Step30()
}
func (__ractx *_raa737b316Ctx) _raa737b316If27() {
	if __ractx._raa737b316Cond28() {
		__ractx._raa737b316Then29()
	}
}
func (__ractx *_raa737b316Ctx) _raa737b316Step31() {
	__ractx.v9, __ractx.v3 = __ractx.v1.Load(__ractx.v2.ID())
}
func (__ractx *_raa737b316Ctx) _raa737b316Cond33() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa737b316Ctx) _raa737b316Step35() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raa737b316Ctx) _raa737b316Then34() {
	__ractx._raa737b316Step35()
}
func (__ractx *_raa737b316Ctx) _raa737b316If32() {
	if __ractx._raa737b316Cond33() {
		__ractx._raa737b316Then34()
	}
}
func (__ractx *_raa737b316Ctx) _raa737b316Cond37() bool {
	return !__ractx.v9.Killed()
}
func (__ractx *_raa737b316Ctx) _raa737b316Step39() {
	__ractx.v0.Fatal("the parent session should still be in the killed state")
}
func (__ractx *_raa737b316Ctx) _raa737b316Then38() {
	__ractx._raa737b316Step39()
}
func (__ractx *_raa737b316Ctx) _raa737b316If36() {
	if __ractx._raa737b316Cond37() {
		__ractx._raa737b316Then38()
	}
}
func (__ractx *_raa737b316Ctx) _raa737b316Cond41() bool {
	return !errors.Is(__ractx.v10, ErrKilled)
}
func (__ractx *_raa737b316Ctx) _raa737b316IfInit42() {
	__ractx.v10 = __ractx.v9.Append(Event{Role: "user", Content: "append after kill"})
}
func (__ractx *_raa737b316Ctx) _raa737b316Step44() {
	__ractx.v0.Fatalf("Append after kill returned error = %v, want ErrKilled", __ractx.v10)
}
func (__ractx *_raa737b316Ctx) _raa737b316Then43() {
	__ractx._raa737b316Step44()
}
func (__ractx *_raa737b316Ctx) _raa737b316If40() {
	__ractx._raa737b316IfInit42()
	if __ractx._raa737b316Cond41() {
		__ractx._raa737b316Then43()
	}
}
func (__ractx *_raa737b316Ctx) _raa737b316Cond46() bool {
	return !errors.Is(__ractx.v11, ErrKilled)
}
func (__ractx *_raa737b316Ctx) _raa737b316IfInit47() {
	__ractx.v11 = __ractx.v9.Kill("kill again")
}
func (__ractx *_raa737b316Ctx) _raa737b316Step49() {
	__ractx.v0.Fatalf("second Kill returned error = %v, want ErrKilled", __ractx.v11)
}
func (__ractx *_raa737b316Ctx) _raa737b316Then48() {
	__ractx._raa737b316Step49()
}
func (__ractx *_raa737b316Ctx) _raa737b316If45() {
	__ractx._raa737b316IfInit47()
	if __ractx._raa737b316Cond46() {
		__ractx._raa737b316Then48()
	}
}
