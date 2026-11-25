package world

import (
	"errors"
	"os"
	"path/filepath"
)

func (__ractx *_ra4edad71eCtx) _ra4edad71eStep19() {
	__ractx.v0.Fatalf("rm inverse pre = %x, want sha256(original)", __ractx.v5.Inverse.Pre)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eThen18() {
	__ractx._ra4edad71eStep19()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIf16() {
	if __ractx._ra4edad71eCond17() {
		__ractx._ra4edad71eThen18()
	}
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eCond21() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIfInit22() {
	_, __ractx.v6 = __ractx.v2.Append("rm a.txt", []Pair{__ractx.v5})
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep24() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eThen23() {
	__ractx._ra4edad71eStep24()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIf20() {
	__ractx._ra4edad71eIfInit22()
	if __ractx._ra4edad71eCond21() {
		__ractx._ra4edad71eThen23()
	}
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep25() {
	__ractx.v7 = filepath.Join(__ractx.v1.State(), "hidden", "a.txt")
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eCond27() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIfInit28() {
	__ractx.v8 = os.WriteFile(__ractx.v7, []byte("attacker-bytes\n"), 0o644)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep30() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eThen29() {
	__ractx._ra4edad71eStep30()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIf26() {
	__ractx._ra4edad71eIfInit28()
	if __ractx._ra4edad71eCond27() {
		__ractx._ra4edad71eThen29()
	}
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eCond32() bool {
	return __ractx.v9 == nil
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIfInit33() {
	_, __ractx.v9 = __ractx.v2.Undo(__ractx.v1)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep35() {
	__ractx.v0.Fatal("undo accepted a tampered hidden pre-image")
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eThen34() {
	__ractx._ra4edad71eStep35()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIf31() {
	__ractx._ra4edad71eIfInit33()
	if __ractx._ra4edad71eCond32() {
		__ractx._ra4edad71eThen34()
		return
	} else {
		__ractx._ra4edad71eElse36()
	}
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eCond38() bool {
	return !errors.Is(__ractx.v9, ErrHiddenDigestMismatch)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep40() {
	__ractx.v0.Fatalf("undo error = %v, want ErrHiddenDigestMismatch", __ractx.v9)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eThen39() {
	__ractx._ra4edad71eStep40()
}
