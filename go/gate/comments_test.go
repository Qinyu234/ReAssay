package gate

import (
	"os"
	"path/filepath"
	"reassay/commentlint"
	"strings"
	"testing"
)

func TestNoCommentsAndNoHanOutsideREADMEZh(t *testing.T) {
	__ractx := &_ra8c719aafCtx{v0: t}
	defer func() {
		value := recover()
		_ra8c719aafRecoverReturn(value)
	}()
	defer func() {
		_ra8c719aafRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8c719aafCtx struct {
	v0     *testing.T
	v1     string
	v2     error
	v3     []commentlint.Finding
	v4     error
	v5     int
	v6     strings.Builder
	v7     commentlint.Finding
	defers []func()
	t9     []commentlint.Finding
}

func (__ractx *_ra8c719aafCtx) _ra8c719aafStep1() {
	__ractx.v1 = repoRoot(__ractx.v0)
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafCond3() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafIfInit4() {
	_, __ractx.v2 = os.Stat(filepath.Join(__ractx.v1, "README.md"))
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafStep6() {
	__ractx.v0.Fatalf("duplicate root README.md is not allowed alongside README_zh.md")
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafThen5() {
	__ractx._ra8c719aafStep6()
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafIf2() {
	__ractx._ra8c719aafIfInit4()
	if __ractx._ra8c719aafCond3() {
		__ractx._ra8c719aafThen5()
	}
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafStep7() {
	__ractx.v3, __ractx.v4 = commentlint.Scan(__ractx.v1)
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafCond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafStep11() {
	__ractx.v0.Fatalf("comment and language scan failed: %v", __ractx.v4)
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafThen10() {
	__ractx._ra8c719aafStep11()
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafIf8() {
	if __ractx._ra8c719aafCond9() {
		__ractx._ra8c719aafThen10()
	}
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafCond13() bool {
	return len(__ractx.v3) == 0
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafThen14() {
	{
		panic(_ra8c719aafReturn)
	}
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafIf12() {
	if __ractx._ra8c719aafCond13() {
		__ractx._ra8c719aafThen14()
	}
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafStep15() {
	__ractx.v5 = len(__ractx.v3)
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafCond17() bool {
	return __ractx.v5 > 20
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafStep19() {
	__ractx.v5 = 20
}
