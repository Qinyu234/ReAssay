package bash

import (
	"os"
	"path/filepath"
	"reassay/world"
	"testing"
)

func _rafaf2da23All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafaf2da23Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestOutsideMountIsMissing(t *testing.T) {
	w := newNamespaceWorld(t, nil)
	mount := testMount()
	for _, script := range []string{"cd /etc", "cd /tmp", "ls /etc",
		"cat /etc/passwd", "find /etc", "cat C:/Windows/win.ini"} {
		_, cwd, _, err := runNamespace(t, w, mount, mount.Path(), script)
		wantNotExist(t, err)
		if cwd != mount.Path() {
			t.Errorf("%q moved cwd to %q", script, cwd)
		}
	}
}
func TestSiblingProjectIsInvisibleEvenWhenOnDisk(t *testing.T) {
	__ractx := &_ra514dff6bCtx{v0: t}
	defer func() {
		value := recover()
		_ra514dff6bRecoverReturn(value)
	}()
	defer func() {
		_ra514dff6bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra514dff6bCtx struct {
	v0     *testing.T
	v1     *world.World
	v2     Mount
	v3     error
	v4     string
	v5     error
	v6     string
	v7     error
	defers []func()
	t9     []string
}

func (__ractx *_ra514dff6bCtx) _ra514dff6bStep1() {
	__ractx.v1 = newNamespaceWorld(__ractx.v0, nil)
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bStep2() {
	__ractx.v2 = testMount()
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bIfInit5() {
	__ractx.v3 = __ractx.v1.CreateDir("other")
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bStep7() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bThen6() {
	__ractx._ra514dff6bStep7()
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bIf3() {
	__ractx._ra514dff6bIfInit5()
	if __ractx._ra514dff6bCond4() {
		__ractx._ra514dff6bThen6()
	}
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bStep8() {
	__ractx.v4 = filepath.Join(filepath.Dir(__ractx.v1.Root()), "other")
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bCond10() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bIfInit11() {
	__ractx.v5 = os.MkdirAll(__ractx.v4, 0o755)
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bStep13() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra514dff6bCtx) _ra514dff6bThen12() {
	__ractx._ra514dff6bStep13()
}
