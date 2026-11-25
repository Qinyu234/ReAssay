package bash

import (
	"os"
	"path/filepath"
	"strings"
)

func (__ractx *_ra470bc1aCtx) _ra470bc1aIf17() {
	if __ractx._ra470bc1aCond18() {
		__ractx._ra470bc1aThen19()
	}
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aCond22() bool {
	return __ractx.v6 != 1
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aStep24() {
	__ractx.v0.Fatalf("exit = %d, want 1", __ractx.v6)
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aThen23() {
	__ractx._ra470bc1aStep24()
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aIf21() {
	if __ractx._ra470bc1aCond22() {
		__ractx._ra470bc1aThen23()
	}
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aCond26() bool {
	return len(__ractx.v7) != 0
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aStep28() {
	__ractx.v0.Fatalf("the rejected external program still produced %d instruction pairs", len(__ractx.v7))
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aThen27() {
	__ractx._ra470bc1aStep28()
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aIf25() {
	if __ractx._ra470bc1aCond26() {
		__ractx._ra470bc1aThen27()
	}
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aCond30() bool {
	return !os.IsNotExist(__ractx.v8)
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aIfInit31() {
	_, __ractx.v8 = os.Stat(filepath.Join(__ractx.v1.Root(), __ractx.v5))
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aStep33() {
	__ractx.v0.Fatalf("the program ran before the refusal; marker exists (stat err = %v)", __ractx.v8)
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aThen32() {
	__ractx._ra470bc1aStep33()
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aIf29() {
	__ractx._ra470bc1aIfInit31()
	if __ractx._ra470bc1aCond30() {
		__ractx._ra470bc1aThen32()
	}
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aRangeValue35() {
	__ractx.t12 = []string{"REASSAY_MAX_FILES", "2", "1", "The program was not run"}
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aCond38() bool {
	return !strings.Contains(__ractx.v2.Error(), __ractx.v9)
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aStep40() {
	__ractx.v0.Fatalf("refusal text is missing %q:\n%s", __ractx.v9, __ractx.v2)
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aThen39() {
	__ractx._ra470bc1aStep40()
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aIf37() {
	if __ractx._ra470bc1aCond38() {
		__ractx._ra470bc1aThen39()
	}
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aLoop36() {
	__ractx._ra470bc1aIf37()
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aRange34() {
	__ractx._ra470bc1aRangeValue35()
	for _, __ractx.v9 = range __ractx.t12 {
		if _ra470bc1aRunLoop(2, func() {
			__ractx._ra470bc1aLoop36()
		}) {
			return
		}
	}
}
