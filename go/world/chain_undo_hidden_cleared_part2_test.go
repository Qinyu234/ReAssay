package world

import (
	"os"
	"path/filepath"
)

func (__ractx *_ra207e03d4Ctx) _ra207e03d4IfInit18() {
	_, __ractx.v6 = __ractx.v2.AppendAtom("rm p", "", "g1", 2, []Pair{__ractx.v5})
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step20() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Then19() {
	__ractx._ra207e03d4Step20()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4If16() {
	__ractx._ra207e03d4IfInit18()
	if __ractx._ra207e03d4Cond17() {
		__ractx._ra207e03d4Then19()
	}
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step21() {
	__ractx.v7, __ractx.v3 = applyOpPair(__ractx.v1, Op{Kind: KindRedirect, Path: "p", Content: []byte("NEW\n")})
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Cond23() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step25() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Then24() {
	__ractx._ra207e03d4Step25()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4If22() {
	if __ractx._ra207e03d4Cond23() {
		__ractx._ra207e03d4Then24()
	}
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Cond27() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4IfInit28() {
	_, __ractx.v8 = __ractx.v2.AppendAtom("write p", "", "g1", 3, []Pair{__ractx.v7})
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step30() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Then29() {
	__ractx._ra207e03d4Step30()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4If26() {
	__ractx._ra207e03d4IfInit28()
	if __ractx._ra207e03d4Cond27() {
		__ractx._ra207e03d4Then29()
	}
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Cond32() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4IfInit33() {
	__ractx.v9 = os.Remove(filepath.Join(__ractx.v1.Root(), "r"))
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step35() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Then34() {
	__ractx._ra207e03d4Step35()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4If31() {
	__ractx._ra207e03d4IfInit33()
	if __ractx._ra207e03d4Cond32() {
		__ractx._ra207e03d4Then34()
	}
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step36() {
	__ractx.v10, __ractx.v3 = __ractx.v1.snapshot()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Cond38() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step40() {
	__ractx.v0.Fatal(__ractx.v3)
}
