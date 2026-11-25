package world

import (
	"os"
	"path/filepath"
)

func (__ractx *_raadd23c61Ctx) _raadd23c61IfInit18() {
	_, __ractx.v6 = __ractx.v2.AppendAtom("rm p", "", "g1", 2, []Pair{__ractx.v5})
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step20() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Then19() {
	__ractx._raadd23c61Step20()
}
func (__ractx *_raadd23c61Ctx) _raadd23c61If16() {
	__ractx._raadd23c61IfInit18()
	if __ractx._raadd23c61Cond17() {
		__ractx._raadd23c61Then19()
	}
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Cond22() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raadd23c61Ctx) _raadd23c61IfInit23() {
	__ractx.v7 = os.Remove(filepath.Join(__ractx.v1.Root(), "r"))
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step25() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Then24() {
	__ractx._raadd23c61Step25()
}
func (__ractx *_raadd23c61Ctx) _raadd23c61If21() {
	__ractx._raadd23c61IfInit23()
	if __ractx._raadd23c61Cond22() {
		__ractx._raadd23c61Then24()
	}
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step26() {
	__ractx.v8, __ractx.v3 = __ractx.v1.snapshot()
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Cond28() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step30() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Then29() {
	__ractx._raadd23c61Step30()
}
func (__ractx *_raadd23c61Ctx) _raadd23c61If27() {
	if __ractx._raadd23c61Cond28() {
		__ractx._raadd23c61Then29()
	}
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step31() {
	__ractx.v9 = filepath.Join(__ractx.v1.State(), "hidden", "p")
	__ractx.v10, __ractx.v3 = os.ReadFile(__ractx.v9)
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Cond33() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step35() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Then34() {
	__ractx._raadd23c61Step35()
}
func (__ractx *_raadd23c61Ctx) _raadd23c61If32() {
	if __ractx._raadd23c61Cond33() {
		__ractx._raadd23c61Then34()
	}
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Cond37() bool {
	return !__ractx.v1.IsHidden("p")
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step39() {
	__ractx.v0.Fatal("test setup failed: p should be in the hidden set")
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Then38() {
	__ractx._raadd23c61Step39()
}
