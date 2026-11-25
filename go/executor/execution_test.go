package executor

import (
	"context"
	"os"
	"path/filepath"
	"reassay/perm"
	"reassay/world"
	"testing"
)

func TestExecuteWritesThroughFilesystem(t *testing.T) {
	__ractx := &_ra568e53fbCtx{v0: t}
	defer func() {
		value := recover()
		_ra568e53fbRecoverReturn(value)
	}()
	defer func() {
		_ra568e53fbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra568e53fbCtx struct {
	v0     *testing.T
	v1     string
	v2     error
	v3     *Executor
	v4     error
	v5     perm.Capability
	v6     Call
	v7     Operation
	v8     Result
	v9     []byte
	v10    []world.Record
	v11    os.FileInfo
	v12    os.FileInfo
	defers []func()
}

func (__ractx *_ra568e53fbCtx) _ra568e53fbStep1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIfInit4() {
	__ractx.v2 = os.WriteFile(filepath.Join(__ractx.v1, "a.txt"), []byte("one\n"), 0o644)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep6() {
	__ractx.v0.Fatalf("create file: %v", __ractx.v2)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen5() {
	__ractx._ra568e53fbStep6()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf2() {
	__ractx._ra568e53fbIfInit4()
	if __ractx._ra568e53fbCond3() {
		__ractx._ra568e53fbThen5()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep7() {
	__ractx.v3, __ractx.v4 = Open(Config{Root: __ractx.v1})
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbCond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep11() {
	__ractx.v0.Fatalf("Open: %v", __ractx.v4)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen10() {
	__ractx._ra568e53fbStep11()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf8() {
	if __ractx._ra568e53fbCond9() {
		__ractx._ra568e53fbThen10()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep12() {
	__ractx.v5, __ractx.v4 = __ractx.v3.Capability("s1")
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbCond14() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep16() {
	__ractx.v0.Fatalf("get default capability: %v", __ractx.v4)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen15() {
	__ractx._ra568e53fbStep16()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf13() {
	if __ractx._ra568e53fbCond14() {
		__ractx._ra568e53fbThen15()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep17() {
	__ractx.v6 = Call{ID: "call-write", Name: "write", Arguments: `{"path":"a.txt","content":"two\n"}`}
	__ractx.v7, __ractx.v8 = __ractx.v3.Execute(context.Background(), __ractx.v5, "s1", __ractx.v6)
}
