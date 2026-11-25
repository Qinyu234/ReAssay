package bash

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

func (__ractx *_raf1e82c24Ctx) _raf1e82c24IfInit9() {
	__ractx.v4 = os.MkdirAll(__ractx.v3, 0o755)
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Then10() {
	__ractx._raf1e82c24Step11()
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24If7() {
	__ractx._raf1e82c24IfInit9()
	if __ractx._raf1e82c24Cond8() {
		__ractx._raf1e82c24Then10()
	}
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Step12() {
	stubFingerprints(__ractx.v0, "SAME")
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Step13() {
	__ractx.v5 = linkCommand(filepath.Join(__ractx.v1.Root(), "evil-link"), __ractx.v3)
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Step14() {
	__ractx.v6, _, __ractx.v7, __ractx.v2 = runExternal(context.Background(), __ractx.v1, "", testMount(), __ractx.v5, nil)
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Cond16() bool {
	return __ractx.v2 == nil
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Cond19() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24IfInit20() {
	_, __ractx.v8 = os.Lstat(filepath.Join(__ractx.v1.Root(), "evil-link"))
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Step22() {
	__ractx.v0.Skipf("this environment cannot create links: %s", __ractx.v6)
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Then21() {
	__ractx._raf1e82c24Step22()
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24If18() {
	__ractx._raf1e82c24IfInit20()
	if __ractx._raf1e82c24Cond19() {
		__ractx._raf1e82c24Then21()
	}
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Step23() {
	__ractx.v0.Fatal("the external program created a link but was not rejected")
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Then17() {
	__ractx._raf1e82c24If18()
	__ractx._raf1e82c24Step23()
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24If15() {
	if __ractx._raf1e82c24Cond16() {
		__ractx._raf1e82c24Then17()
	}
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Cond25() bool {
	return len(__ractx.v7) != 0
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Step27() {
	__ractx.v0.Fatalf("the rejected link change still produced %d instruction pairs", len(__ractx.v7))
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Then26() {
	__ractx._raf1e82c24Step27()
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24If24() {
	if __ractx._raf1e82c24Cond25() {
		__ractx._raf1e82c24Then26()
	}
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Cond29() bool {
	return !strings.Contains(__ractx.v2.Error(),
		"evil-link") || !strings.Contains(__ractx.v2.Error(), "not recorded in the command chain")
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Step31() {
	__ractx.v0.Fatalf("refusal text does not name the link:\n%s", __ractx.v2)
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Then30() {
	__ractx._raf1e82c24Step31()
}
