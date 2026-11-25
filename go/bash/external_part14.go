package bash

import (
	"context"
	"fmt"
	osexec "os/exec"
	"reassay/world"
)

type _ra14adc20aCtx struct {
	v0     context.Context
	v1     *world.World
	v2     string
	v3     Mount
	v4     []string
	v5     []string
	t6     string
	t7     int
	t8     []world.Pair
	t9     error
	v10    int
	v11    error
	v12    *world.Snapshot
	v13    error
	v14    []string
	v15    world.StateFingerprint
	v16    *osexec.Cmd
	v17    string
	v18    bool
	v19    string
	v20    resourceState
	v21    []byte
	v22    error
	v23    string
	v24    error
	v25    world.StateFingerprint
	v26    []string
	v27    []string
	v28    *world.Snapshot
	v29    []world.Pair
	v30    resourceState
	v31    world.Effect
	v32    world.Pair
	v33    error
	v34    *osexec.ExitError
	defers []func()
	t36    []world.Effect
}

func (__ractx *_ra14adc20aCtx) _ra14adc20aStep1() {
	__ractx.v10, __ractx.v11 = world.MaxFiles()
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond3() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen4() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = "", 1, nil,
			fmt.Errorf("cannot determine the file accounting limit for external comm"+"ands; refusing to run: %w", __ractx.v11)
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf2() {
	if __ractx._ra14adc20aCond3() {
		__ractx._ra14adc20aThen4()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep5() {
	__ractx.v12, __ractx.v11 = __ractx.v1.Capture()
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond7() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen8() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = "", 1, nil, __ractx.v11
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf6() {
	if __ractx._ra14adc20aCond7() {
		__ractx._ra14adc20aThen8()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond10() bool {
	return len(__ractx.v12.Files) > __ractx.v10
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen11() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = "", 1, nil,
			fmt.Errorf("the world has %d files, more than the per-run accounting lim"+
				"it for external commands %d (environment variable REASSAY_MA"+
				"X_FILES). Each external command reads the whole world before"+
				" and after the run, so startup gets slower as the file count"+
				" grows; raise REASSAY_MAX_FILES (a positive integer, e.g. 50"+
				"0000) or narrow the project scope and try again. The program"+" was not run and the world was not changed",
				len(__ractx.v12.Files), __ractx.v10)
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf9() {
	if __ractx._ra14adc20aCond10() {
		__ractx._ra14adc20aThen11()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond13() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIfInit14() {
	__ractx.v13 = resetScratch(__ractx.v1)
}
