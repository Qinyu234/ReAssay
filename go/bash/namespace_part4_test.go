package bash

import (
	"errors"
	"reassay/world"
	"testing"
)

func _ra2c76cb6bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2c76cb6bReturn {
		panic(value)
	}
}
func _ra2c76cb6bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2c76cb6bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2c76cb6bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2c76cb6bLoop)
	if !_ra2c76cb6bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2c76cb6bLoopMatches(signal _ra2c76cb6bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2c76cb6bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2c76cb6bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func wantNotExist(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected ENOENT, got success")
	}
	if !errors.Is(err, ErrNotExist) {
		t.Fatalf("error = %v, want ENOENT", err)
	}
}
func TestSyntheticRootAndAccountLayers(t *testing.T) {
	__ractx := &_rad41e037fCtx{v0: t}
	defer func() {
		value := recover()
		_rad41e037fRecoverReturn(value)
	}()
	defer func() {
		_rad41e037fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad41e037fCtx struct {
	v0     *testing.T
	v1     *world.World
	v2     Mount
	v3     string
	v4     string
	v5     int
	v6     error
	defers []func()
}

func (__ractx *_rad41e037fCtx) _rad41e037fStep1() {
	__ractx.v1 = newNamespaceWorld(__ractx.v0, map[string]string{"a.txt": "x\n"})
}
func (__ractx *_rad41e037fCtx) _rad41e037fStep2() {
	__ractx.v2 = testMount()
}
func (__ractx *_rad41e037fCtx) _rad41e037fStep3() {
	__ractx.v3, __ractx.v4, __ractx.v5, __ractx.v6 = runNamespace(__ractx.v0,
		__ractx.v1, __ractx.v2, __ractx.v2.Path(), "cd / ; ls ; pwd")
}
func (__ractx *_rad41e037fCtx) _rad41e037fCond5() bool {
	return __ractx.v6 != nil || __ractx.v5 != 0
}
func (__ractx *_rad41e037fCtx) _rad41e037fStep7() {
	__ractx.v0.Fatalf("exit = %d, err = %v", __ractx.v5, __ractx.v6)
}
func (__ractx *_rad41e037fCtx) _rad41e037fThen6() {
	__ractx._rad41e037fStep7()
}
