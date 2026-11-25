package world

import (
	"os"
	"testing"
)

func TestRenameChangesOnlyCase(t *testing.T) {
	__ractx := &_ra1f23daccCtx{v0: t}
	defer func() {
		value := recover()
		_ra1f23daccRecoverReturn(value)
	}()
	defer func() {
		_ra1f23daccRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1f23daccCtx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     string
	v5     error
	v6     []os.DirEntry
	v7     error
	v8     []string
	v9     os.DirEntry
	defers []func()
	t11    []os.DirEntry
}

func (__ractx *_ra1f23daccCtx) _ra1f23daccStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccIfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("a.txt", []byte("hello"))
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccThen5() {
	__ractx._ra1f23daccStep6()
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccIf2() {
	__ractx._ra1f23daccIfInit4()
	if __ractx._ra1f23daccCond3() {
		__ractx._ra1f23daccThen5()
	}
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccIfInit9() {
	__ractx.v3 = __ractx.v1.Rename("a.txt", "A.TXT")
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccStep11() {
	__ractx.v0.Fatalf("case-only rename: %v", __ractx.v3)
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccThen10() {
	__ractx._ra1f23daccStep11()
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccIf7() {
	__ractx._ra1f23daccIfInit9()
	if __ractx._ra1f23daccCond8() {
		__ractx._ra1f23daccThen10()
	}
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccCond13() bool {
	return __ractx.v5 != nil || __ractx.v4 != "hello"
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccIfInit14() {
	__ractx.v4, __ractx.v5 = __ractx.v1.Read("A.TXT")
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccStep16() {
	__ractx.v0.Fatalf("Read(A.TXT) = %q, %v", __ractx.v4, __ractx.v5)
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccThen15() {
	__ractx._ra1f23daccStep16()
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccIf12() {
	__ractx._ra1f23daccIfInit14()
	if __ractx._ra1f23daccCond13() {
		__ractx._ra1f23daccThen15()
	}
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccStep17() {
	__ractx.v6, __ractx.v7 = os.ReadDir(__ractx.v1.Root())
}
