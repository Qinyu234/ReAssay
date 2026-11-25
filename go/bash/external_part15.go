package bash

import (
	"fmt"
	osexec "os/exec"
	"path/filepath"
)

func (__ractx *_ra14adc20aCtx) _ra14adc20aThen15() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = "", 1, nil,
			fmt.Errorf("cannot reset .reassay/tmp before running the external progra"+
				"m: %w; refusing to run, to avoid changing the world while th"+"e state is unclear", __ractx.v13)
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf12() {
	__ractx._ra14adc20aIfInit14()
	if __ractx._ra14adc20aCond13() {
		__ractx._ra14adc20aThen15()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep16() {
	__ractx.v14, __ractx.v11 = scanLinks(__ractx.v1)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond18() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen19() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = "", 1, nil,
			fmt.Errorf("cannot scan the world's links before running the external pr"+
				"ogram: %w; refusing to run, to avoid later paths escaping th"+"e world", __ractx.v11)
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf17() {
	if __ractx._ra14adc20aCond18() {
		__ractx._ra14adc20aThen19()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep20() {
	__ractx.v15, __ractx.v11 = takeFingerprint(__ractx.v1)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond22() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen23() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = "", 1, nil,
			fmt.Errorf("cannot fingerprint .reassay/ before running the external pro"+
				"gram: %w; refusing to run (unreadable files must not be skip"+
				"ped, since skipping them leaves a hole for an attacker)", __ractx.v11)
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf21() {
	if __ractx._ra14adc20aCond22() {
		__ractx._ra14adc20aThen23()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep24() {
	__ractx.v16 = osexec.CommandContext(__ractx.v0, __ractx.v4[0], __ractx.v4[1:]...)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep25() {
	__ractx.v16.Dir = filepath.Join(__ractx.v1.Root(), filepath.FromSlash(__ractx.v2))
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep26() {
	__ractx.v16.Env = childEnv(__ractx.v1, __ractx.v5)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep27() {
	__ractx.v17, __ractx.v18 = effectKind(__ractx.v4[0])
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep28() {
	__ractx.v19 = __ractx.v16.Dir
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond30() bool {
	return __ractx.v18
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep32() {
	__ractx.v20 = observeResources(__ractx.v0, __ractx.v17, __ractx.v19)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen31() {
	__ractx._ra14adc20aStep32()
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf29() {
	if __ractx._ra14adc20aCond30() {
		__ractx._ra14adc20aThen31()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep33() {
	__ractx.v21, __ractx.v22 = __ractx.v16.CombinedOutput()
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep34() {
	__ractx.v23 = HideHostRootText(__ractx.v1, __ractx.v3, string(__ractx.v21))
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond36() bool {
	return __ractx.v24 != nil
}
