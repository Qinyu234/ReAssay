package cases

import (
	"os"
	"path/filepath"
	"testing"
)

func _raf4cee081Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCopyTreeRejectsSymlinks(t *testing.T) {
	__ractx := &_ra9d0b8e3bCtx{v0: t}
	defer func() {
		value := recover()
		_ra9d0b8e3bRecoverReturn(value)
	}()
	defer func() {
		_ra9d0b8e3bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9d0b8e3bCtx struct {
	v0     *testing.T
	v1     string
	v2     string
	v3     error
	v4     error
	v5     []byte
	v6     error
	v7     error
	v8     error
	defers []func()
}

func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bStep1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bStep2() {
	__ractx.v2 = __ractx.v0.TempDir()
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bIfInit5() {
	__ractx.v3 = os.WriteFile(filepath.Join(__ractx.v1, "file.txt"), []byte("value"), 0o644)
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bStep7() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bThen6() {
	__ractx._ra9d0b8e3bStep7()
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bIf3() {
	__ractx._ra9d0b8e3bIfInit5()
	if __ractx._ra9d0b8e3bCond4() {
		__ractx._ra9d0b8e3bThen6()
	}
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bCond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bIfInit10() {
	__ractx.v4 = copyTree(__ractx.v1, __ractx.v2)
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bStep12() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bThen11() {
	__ractx._ra9d0b8e3bStep12()
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bIf8() {
	__ractx._ra9d0b8e3bIfInit10()
	if __ractx._ra9d0b8e3bCond9() {
		__ractx._ra9d0b8e3bThen11()
	}
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bStep13() {
	__ractx.v5, __ractx.v6 = os.ReadFile(filepath.Join(__ractx.v2, "file.txt"))
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bCond15() bool {
	return __ractx.v6 != nil || string(__ractx.v5) != "value"
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bStep17() {
	__ractx.v0.Fatalf("copy failed: %q, %v", __ractx.v5, __ractx.v6)
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bThen16() {
	__ractx._ra9d0b8e3bStep17()
}
