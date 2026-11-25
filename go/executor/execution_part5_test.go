package executor

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestExecuteReauthorizesWrite(t *testing.T) {
	__ractx := &_ra1a74192eCtx{v0: t}
	defer func() {
		value := recover()
		_ra1a74192eRecoverReturn(value)
	}()
	defer func() {
		_ra1a74192eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1a74192eCtx struct {
	v0     *testing.T
	v1     string
	v2     error
	v3     *Executor
	v4     error
	v5     Call
	v6     Operation
	v7     Result
	v8     []byte
	defers []func()
}

func (__ractx *_ra1a74192eCtx) _ra1a74192eStep1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eIfInit4() {
	__ractx.v2 = os.WriteFile(filepath.Join(__ractx.v1, "a.txt"), []byte("one\n"), 0o644)
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eStep6() {
	__ractx.v0.Fatalf("create file: %v", __ractx.v2)
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eThen5() {
	__ractx._ra1a74192eStep6()
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eIf2() {
	__ractx._ra1a74192eIfInit4()
	if __ractx._ra1a74192eCond3() {
		__ractx._ra1a74192eThen5()
	}
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eStep7() {
	__ractx.v3, __ractx.v4 = Open(Config{Root: __ractx.v1})
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eCond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eStep11() {
	__ractx.v0.Fatalf("Open: %v", __ractx.v4)
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eThen10() {
	__ractx._ra1a74192eStep11()
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eIf8() {
	if __ractx._ra1a74192eCond9() {
		__ractx._ra1a74192eThen10()
	}
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eStep12() {
	__ractx.v5 = Call{ID: "call-write", Name: "write", Arguments: `{"path":"a.txt","content":"hacked\n"}`}
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eStep13() {
	__ractx.v6, __ractx.v7 = __ractx.v3.Execute(context.Background(), readOnlyCapability(__ractx.v0), "s1", __ractx.v5)
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eCond15() bool {
	return !__ractx.v6.Denied
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eStep17() {
	__ractx.v0.Fatalf("write under a read-only capability was not denied: %+v", __ractx.v6)
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eThen16() {
	__ractx._ra1a74192eStep17()
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eIf14() {
	if __ractx._ra1a74192eCond15() {
		__ractx._ra1a74192eThen16()
	}
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eCond19() bool {
	return __ractx.v7.ExitCode != -1
}
