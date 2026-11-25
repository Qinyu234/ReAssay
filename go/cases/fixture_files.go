package cases

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func CheckFixtureFiles(dir string, plan Plan) (result1 error) {
	__ractx := &_ra8cc4a41dCtx{v0: dir, v1: plan}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra8cc4a41dRecoverReturn(value)
	}()
	defer func() {
		_ra8cc4a41dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8cc4a41dCtx struct {
	v0     string
	v1     Plan
	t2     error
	v3     map[string]bool
	v4     bool
	v5     string
	v6     os.FileInfo
	v7     error
	v8     string
	v9     string
	v10    error
	defers []func()
	t12    []string
	t13    []string
}

func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dStep1() {
	__ractx.v3 = make(map[string]bool)
	__ractx.v4 = false
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dRangeValue3() {
	__ractx.t12 = __ractx.v1.SourceFiles
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dCond6() bool {
	return __ractx.v3[__ractx.v5]
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dThen7() {
	{
		__ractx.t2 = fmt.Errorf("%s: duplicate source file %q", __ractx.v1.ID, __ractx.v5)
		panic(_ra8cc4a41dReturn)
	}
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dIf5() {
	if __ractx._ra8cc4a41dCond6() {
		__ractx._ra8cc4a41dThen7()
	}
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dStep8() {
	__ractx.v3[__ractx.v5] = true
	__ractx.v6, __ractx.v7 = os.Stat(filepath.Join(__ractx.v0, filepath.FromSlash(__ractx.v5)))
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dCond10() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dThen11() {
	{
		__ractx.t2 = fmt.Errorf("%s: source file %q: %w", __ractx.v1.ID, __ractx.v5, __ractx.v7)
		panic(_ra8cc4a41dReturn)
	}
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dIf9() {
	if __ractx._ra8cc4a41dCond10() {
		__ractx._ra8cc4a41dThen11()
	}
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dCond13() bool {
	return !__ractx.v6.Mode().IsRegular()
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dThen14() {
	{
		__ractx.t2 = fmt.Errorf("%s: source path %q is not a regular file", __ractx.v1.ID, __ractx.v5)
		panic(_ra8cc4a41dReturn)
	}
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dIf12() {
	if __ractx._ra8cc4a41dCond13() {
		__ractx._ra8cc4a41dThen14()
	}
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dStep15() {
	__ractx.v8 = strings.ToLower(filepath.Base(__ractx.v5))
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dCond17() bool {
	return isTestCase(__ractx.v5, __ractx.v8)
}
func (__ractx *_ra8cc4a41dCtx) _ra8cc4a41dStep19() {
	__ractx.v4 = true
}
