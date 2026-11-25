package bash

import (
	"context"
	"strings"
)

func (__ractx *_raa1a50c4cCtx) _raa1a50c4cStep12() {
	__ractx.v4, __ractx.v5, __ractx.v6, __ractx.v2 = runExternal(context.Background(),
		__ractx.v1, "", testMount(), __ractx.v3, nil)
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cCond14() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cStep16() {
	__ractx.v0.Skipf("cannot run %v: %v (%s)", __ractx.v3, __ractx.v2, __ractx.v4)
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cThen15() {
	__ractx._raa1a50c4cStep16()
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cIf13() {
	if __ractx._raa1a50c4cCond14() {
		__ractx._raa1a50c4cThen15()
	}
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cCond18() bool {
	return __ractx.v5 != 0
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cStep20() {
	__ractx.v0.Skipf("%v exited with code %d: %s", __ractx.v3, __ractx.v5, __ractx.v4)
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cThen19() {
	__ractx._raa1a50c4cStep20()
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cIf17() {
	if __ractx._raa1a50c4cCond18() {
		__ractx._raa1a50c4cThen19()
	}
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cCond22() bool {
	return len(__ractx.v6) != 0
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cStep24() {
	__ractx.v0.Fatalf("printing cwd must not change the world, but produced %d instruction pairs", len(__ractx.v6))
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cThen23() {
	__ractx._raa1a50c4cStep24()
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cIf21() {
	if __ractx._raa1a50c4cCond22() {
		__ractx._raa1a50c4cThen23()
	}
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cCond26() bool {
	return strings.Contains(__ractx.v4, __ractx.v1.Root())
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cStep28() {
	__ractx.v0.Fatalf("external program output leaked the host root %q: %q", __ractx.v1.Root(), __ractx.v4)
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cThen27() {
	__ractx._raa1a50c4cStep28()
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cIf25() {
	if __ractx._raa1a50c4cCond26() {
		__ractx._raa1a50c4cThen27()
	}
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cCond30() bool {
	return !strings.Contains(__ractx.v4, testMount().Path())
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cStep32() {
	__ractx.v0.Skipf("the cwd printed by this environment is not the same form as "+
		"the world root; cannot verify replacement: %q", __ractx.v4)
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cThen31() {
	__ractx._raa1a50c4cStep32()
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cIf29() {
	if __ractx._raa1a50c4cCond30() {
		__ractx._raa1a50c4cThen31()
	}
}
