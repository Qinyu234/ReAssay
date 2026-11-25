package world

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRejectsParentAndDotPaths(t *testing.T) {
	w := tempWorld(t)
	for _, name := range []string{"../escape.txt", ".hidden", "a/.hidden", "/abs.txt", "C:/x.txt", "a/../../x"} {
		if err := w.WriteBytes(name, []byte("x")); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("WriteBytes(%q) = %v, want ErrInvalidPath", name, err)
		}
	}
}
func TestRejectsReservedAndStreamNames(t *testing.T) {
	w := tempWorld(t)
	for _, name := range []string{"CON", "con.txt", "COM1.log", "LPT9", "NUL", "aux:stream", "tail.", "tail "} {
		if err := w.WriteBytes(name, []byte("x")); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("WriteBytes(%q) = %v, want ErrInvalidPath", name, err)
		}
	}
}
func TestReadDoesNotCreateMissingParents(t *testing.T) {
	__ractx := &_rabd2cc9ccCtx{v0: t}
	defer func() {
		value := recover()
		_rabd2cc9ccRecoverReturn(value)
	}()
	defer func() {
		_rabd2cc9ccRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rabd2cc9ccCtx struct {
	v0     *testing.T
	v1     *World
	v2     bool
	v3     error
	v4     error
	v5     error
	defers []func()
}

func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = __ractx.v1.ExistsFile("missing/deep.txt")
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccCond3() bool {
	return __ractx.v3 != nil || __ractx.v2
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccStep5() {
	__ractx.v0.Fatalf("ExistsFile = %v, %v", __ractx.v2, __ractx.v3)
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccThen4() {
	__ractx._rabd2cc9ccStep5()
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccIf2() {
	if __ractx._rabd2cc9ccCond3() {
		__ractx._rabd2cc9ccThen4()
	}
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccCond7() bool {
	return __ractx.v4 == nil
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccIfInit8() {
	_, __ractx.v4 = __ractx.v1.Read("missing/deep.txt")
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccStep10() {
	__ractx.v0.Fatal("read of missing file succeeded")
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccThen9() {
	__ractx._rabd2cc9ccStep10()
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccIf6() {
	__ractx._rabd2cc9ccIfInit8()
	if __ractx._rabd2cc9ccCond7() {
		__ractx._rabd2cc9ccThen9()
	}
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccCond12() bool {
	return !errors.Is(__ractx.v5, os.ErrNotExist)
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccIfInit13() {
	_, __ractx.v5 = os.Stat(filepath.Join(__ractx.v1.Root(), "missing"))
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccStep15() {
	__ractx.v0.Fatalf("read created parent dir: %v", __ractx.v5)
}
func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccThen14() {
	__ractx._rabd2cc9ccStep15()
}
