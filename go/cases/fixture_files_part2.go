package cases

import (
	"fmt"
	"os"
	"path/filepath"
)

func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dThen18() {
	__ractx._ra8cc4a41dStep19()
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dIf16() {
	if __ractx._ra8cc4a41dCond17() {
		__ractx._ra8cc4a41dThen18()
	}
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dLoop4() {
	__ractx._ra8cc4a41dIf5()
	__ractx._ra8cc4a41dStep8()
	__ractx._ra8cc4a41dIf9()
	__ractx._ra8cc4a41dIf12()
	__ractx._ra8cc4a41dStep15()
	__ractx._ra8cc4a41dIf16()
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dRange2() {
	__ractx._ra8cc4a41dRangeValue3()
	for _, __ractx.v5 = range __ractx.t12 {
		if _ra8cc4a41dRunLoop(1, func() {
			__ractx._ra8cc4a41dLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dCond21() bool {
	return !__ractx.v4
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dThen22() {
	{
		__ractx.t2 = fmt.Errorf("%s: source_files must include a test file", __ractx.v1.ID)
		panic(_ra8cc4a41dReturn)
	}
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dIf20() {
	if __ractx._ra8cc4a41dCond21() {
		__ractx._ra8cc4a41dThen22()
	}
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dRangeValue24() {
	__ractx.t13 = __ractx.v1.ExcludedPaths
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dCond27() bool {
	return __ractx.v10 == nil
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dIfInit28() {
	_, __ractx.v10 = os.Stat(filepath.Join(__ractx.v0, filepath.FromSlash(__ractx.v9)))
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dThen29() {
	{
		__ractx.t2 = fmt.Errorf("%s: excluded path %q exists", __ractx.v1.ID, __ractx.v9)
		panic(_ra8cc4a41dReturn)
	}
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dIf26() {
	__ractx._ra8cc4a41dIfInit28()
	if __ractx._ra8cc4a41dCond27() {
		__ractx._ra8cc4a41dThen29()
	}
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dLoop25() {
	__ractx._ra8cc4a41dIf26()
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dRange23() {
	__ractx._ra8cc4a41dRangeValue24()
	for _, __ractx.v9 = range __ractx.t13 {
		if _ra8cc4a41dRunLoop(2, func() {
			__ractx._ra8cc4a41dLoop25()
		}) {
			return
		}
	}
}
func (__ractx *_ra8cc4a41dCtx) execute() {
	__ractx._ra8cc4a41dStep1()
	__ractx._ra8cc4a41dRange2()
	__ractx._ra8cc4a41dIf20()
	__ractx._ra8cc4a41dRange23()
	{
		__ractx.t2 = checkObsoletePlans(__ractx.v0, __ractx.v1.ID)
		panic(_ra8cc4a41dReturn)
	}
}

var _ra8cc4a41dReturn = &struct{}{}

type _ra8cc4a41dLoop struct {
	id        int
	breakLoop bool
}
