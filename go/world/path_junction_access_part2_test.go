package world

import (
	"errors"
	"os"
)

func (__ractx *_rae08637b1Ctx) _rae08637b1If14() {
	if __ractx._rae08637b1Cond15() {
		__ractx._rae08637b1Then16()
	}
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Cond19() bool {
	return !isLinkInfo(__ractx.v7)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Step21() {
	__ractx.v0.Fatalf("junction mode %v not recognized as a link", __ractx.v7.Mode())
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Then20() {
	__ractx._rae08637b1Step21()
}
func (__ractx *_rae08637b1Ctx) _rae08637b1If18() {
	if __ractx._rae08637b1Cond19() {
		__ractx._rae08637b1Then20()
	}
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Cond23() bool {
	return __ractx.v7.Mode()&os.ModeSymlink == 0
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Step25() {
	__ractx.v0.Logf("verified: os.Lstat(junction).Mode() = %v (ModeIrregular, not ModeSymlink)", __ractx.v7.Mode())
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Then24() {
	__ractx._rae08637b1Step25()
}
func (__ractx *_rae08637b1Ctx) _rae08637b1If22() {
	if __ractx._rae08637b1Cond23() {
		__ractx._rae08637b1Then24()
	}
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Cond27() bool {
	return !errors.Is(__ractx.v9, ErrEscapes)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1IfInit28() {
	_, __ractx.v9 = __ractx.v1.Read("link/secret.txt")
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Step30() {
	__ractx.v0.Fatalf("Read through junction = %v, want ErrEscapes", __ractx.v9)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Then29() {
	__ractx._rae08637b1Step30()
}
func (__ractx *_rae08637b1Ctx) _rae08637b1If26() {
	__ractx._rae08637b1IfInit28()
	if __ractx._rae08637b1Cond27() {
		__ractx._rae08637b1Then29()
	}
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Cond32() bool {
	return !errors.Is(__ractx.v10, ErrEscapes)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1IfInit33() {
	_, __ractx.v10 = __ractx.v1.Read("link")
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Step35() {
	__ractx.v0.Fatalf("Read(junction itself) = %v, want ErrEscapes", __ractx.v10)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Then34() {
	__ractx._rae08637b1Step35()
}
func (__ractx *_rae08637b1Ctx) _rae08637b1If31() {
	__ractx._rae08637b1IfInit33()
	if __ractx._rae08637b1Cond32() {
		__ractx._rae08637b1Then34()
	}
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Cond37() bool {
	return !errors.Is(__ractx.v11, ErrEscapes)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1IfInit38() {
	__ractx.v11 = __ractx.v1.WriteBytes("link/evil.txt", []byte("pwn"))
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Step40() {
	__ractx.v0.Fatalf("WriteBytes through junction = %v, want ErrEscapes", __ractx.v11)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Then39() {
	__ractx._rae08637b1Step40()
}
