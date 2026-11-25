package world

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func caseInsensitiveFS(t *testing.T, root string) bool {
	t.Helper()
	const probe = "ReAssayCaseProbe"
	if err := os.WriteFile(filepath.Join(root, probe), []byte("x"), 0o644); err != nil {
		t.Fatalf("write case probe: %v", err)
	}
	defer os.Remove(filepath.Join(root, probe))
	_, err := os.Lstat(filepath.Join(root, strings.ToLower(probe)))
	return err == nil
}
func exactEntry(t *testing.T, dir, name string) (result1 bool) {
	__ractx := &_ra86f63e1bCtx{v0: t, v1: dir, v2: name}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra86f63e1bRecoverReturn(value)
	}()
	defer func() {
		_ra86f63e1bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra86f63e1bCtx struct {
	v0     *testing.T
	v1     string
	v2     string
	t3     bool
	v4     []os.DirEntry
	v5     error
	v6     os.DirEntry
	defers []func()
	t8     []os.DirEntry
}

func (__ractx *_ra86f63e1bCtx) _ra86f63e1bStep1() {
	__ractx.v0.Helper()
	__ractx.v4, __ractx.v5 = os.ReadDir(__ractx.v1)
}
func (__ractx *_ra86f63e1bCtx) _ra86f63e1bCond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra86f63e1bCtx) _ra86f63e1bStep5() {
	__ractx.v0.Fatalf("readdir %s: %v", __ractx.v1, __ractx.v5)
}
func (__ractx *_ra86f63e1bCtx) _ra86f63e1bThen4() {
	__ractx._ra86f63e1bStep5()
}
func (__ractx *_ra86f63e1bCtx) _ra86f63e1bIf2() {
	if __ractx._ra86f63e1bCond3() {
		__ractx._ra86f63e1bThen4()
	}
}
func (__ractx *_ra86f63e1bCtx) _ra86f63e1bRangeValue7() {
	__ractx.t8 = __ractx.v4
}
func (__ractx *_ra86f63e1bCtx) _ra86f63e1bCond10() bool {
	return __ractx.v6.Name() == __ractx.v2
}
func (__ractx *_ra86f63e1bCtx) _ra86f63e1bThen11() {
	{
		__ractx.t3 = true
		panic(_ra86f63e1bReturn)
	}
}
func (__ractx *_ra86f63e1bCtx) _ra86f63e1bIf9() {
	if __ractx._ra86f63e1bCond10() {
		__ractx._ra86f63e1bThen11()
	}
}
func (__ractx *_ra86f63e1bCtx) _ra86f63e1bLoop8() {
	__ractx._ra86f63e1bIf9()
}
func (__ractx *_ra86f63e1bCtx) _ra86f63e1bRange6() {
	__ractx._ra86f63e1bRangeValue7()
	for _, __ractx.v6 = range __ractx.t8 {
		if _ra86f63e1bRunLoop(1, func() {
			__ractx._ra86f63e1bLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra86f63e1bCtx) execute() {
	__ractx._ra86f63e1bStep1()
	__ractx._ra86f63e1bIf2()
	__ractx._ra86f63e1bRange6()
	{
		__ractx.t3 = false
		panic(_ra86f63e1bReturn)
	}
}
