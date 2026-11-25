package world

import (
	"errors"
	"os"
)

func (__ractx *_radf101357Ctx) _radf101357Cond18() bool {
	return __ractx.v3 != nil
}
func (__ractx *_radf101357Ctx) _radf101357Step20() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_radf101357Ctx) _radf101357Then19() {
	__ractx._radf101357Step20()
}
func (__ractx *_radf101357Ctx) _radf101357If17() {
	if __ractx._radf101357Cond18() {
		__ractx._radf101357Then19()
	}
}
func (__ractx *_radf101357Ctx) _radf101357Cond22() bool {
	return !errors.Is(__ractx.v7, ErrLegacyChain)
}
func (__ractx *_radf101357Ctx) _radf101357IfInit23() {
	_, __ractx.v7 = __ractx.v2.Records()
}
func (__ractx *_radf101357Ctx) _radf101357Step25() {
	__ractx.v0.Fatalf("Records error = %v, want ErrLegacyChain", __ractx.v7)
}
func (__ractx *_radf101357Ctx) _radf101357Then24() {
	__ractx._radf101357Step25()
}
func (__ractx *_radf101357Ctx) _radf101357If21() {
	__ractx._radf101357IfInit23()
	if __ractx._radf101357Cond22() {
		__ractx._radf101357Then24()
	}
}
func (__ractx *_radf101357Ctx) _radf101357Cond27() bool {
	return !errors.Is(__ractx.v8, ErrLegacyChain)
}
func (__ractx *_radf101357Ctx) _radf101357IfInit28() {
	__ractx.v8 = __ractx.v2.Verify()
}
func (__ractx *_radf101357Ctx) _radf101357Step30() {
	__ractx.v0.Fatalf("Verify error = %v, want ErrLegacyChain", __ractx.v8)
}
func (__ractx *_radf101357Ctx) _radf101357Then29() {
	__ractx._radf101357Step30()
}
func (__ractx *_radf101357Ctx) _radf101357If26() {
	__ractx._radf101357IfInit28()
	if __ractx._radf101357Cond27() {
		__ractx._radf101357Then29()
	}
}
func (__ractx *_radf101357Ctx) _radf101357Cond32() bool {
	return !errors.Is(__ractx.v9, ErrLegacyChain)
}
func (__ractx *_radf101357Ctx) _radf101357IfInit33() {
	_, __ractx.v9 = __ractx.v2.Append("write b.txt", nil)
}
func (__ractx *_radf101357Ctx) _radf101357Step35() {
	__ractx.v0.Fatalf("Append error = %v, want ErrLegacyChain", __ractx.v9)
}
func (__ractx *_radf101357Ctx) _radf101357Then34() {
	__ractx._radf101357Step35()
}
func (__ractx *_radf101357Ctx) _radf101357If31() {
	__ractx._radf101357IfInit33()
	if __ractx._radf101357Cond32() {
		__ractx._radf101357Then34()
	}
}
func (__ractx *_radf101357Ctx) _radf101357Step36() {
	__ractx.v10, __ractx.v3 = os.ReadFile(__ractx.v2.Path())
}
func (__ractx *_radf101357Ctx) _radf101357Cond38() bool {
	return __ractx.v3 != nil
}
func (__ractx *_radf101357Ctx) _radf101357Step40() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_radf101357Ctx) _radf101357Then39() {
	__ractx._radf101357Step40()
}
