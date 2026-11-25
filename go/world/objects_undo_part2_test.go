package world

import (
	"encoding/hex"
	"errors"
	"os"
)

func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Cond18() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77IfInit19() {
	__ractx.v7 = __ractx.v1.WriteBytes("p", []byte("NEW\n"))
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Step21() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Then20() {
	__ractx._ra8ded9c77Step21()
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77If17() {
	__ractx._ra8ded9c77IfInit19()
	if __ractx._ra8ded9c77Cond18() {
		__ractx._ra8ded9c77Then20()
	}
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Step22() {
	__ractx.v8 = hex.EncodeToString(__ractx.v4.Pre)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Cond24() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77IfInit25() {
	__ractx.v9 = os.WriteFile(__ractx.v1.objects.blobPath(__ractx.v8), []byte("forged\n"), 0o644)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Step27() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Then26() {
	__ractx._ra8ded9c77Step27()
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77If23() {
	__ractx._ra8ded9c77IfInit25()
	if __ractx._ra8ded9c77Cond24() {
		__ractx._ra8ded9c77Then26()
	}
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Cond29() bool {
	return !errors.Is(__ractx.v10, (ErrBlobCorrupt{Digest: __ractx.v8}))
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77IfInit30() {
	__ractx.v10 = __ractx.v4.Apply(__ractx.v1)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Step32() {
	__ractx.v0.Fatalf("undo = %v, want ErrBlobCorrupt", __ractx.v10)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Then31() {
	__ractx._ra8ded9c77Step32()
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77If28() {
	__ractx._ra8ded9c77IfInit30()
	if __ractx._ra8ded9c77Cond29() {
		__ractx._ra8ded9c77Then31()
	}
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Step33() {
	__ractx.v11, __ractx.v5 = __ractx.v1.ReadBytes("p")
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Cond35() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Step37() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Then36() {
	__ractx._ra8ded9c77Step37()
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77If34() {
	if __ractx._ra8ded9c77Cond35() {
		__ractx._ra8ded9c77Then36()
	}
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Cond39() bool {
	return string(__ractx.v11) != "NEW\n"
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Step41() {
	__ractx.v0.Fatalf("a failed undo should not change the world: p = %q", __ractx.v11)
}
