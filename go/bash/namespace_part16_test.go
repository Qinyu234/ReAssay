package bash

import (
	"reassay/world"
	"testing"
)

func _ra8e25f30bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8e25f30bLoop)
	if !_ra8e25f30bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8e25f30bLoopMatches(signal _ra8e25f30bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8e25f30bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8e25f30bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSyntheticLayersRefuseReadsWritesAndMoves(t *testing.T) {
	__ractx := &_rac98188eaCtx{v0: t}
	defer func() {
		value := recover()
		_rac98188eaRecoverReturn(value)
	}()
	defer func() {
		_rac98188eaRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac98188eaCtx struct {
	v0     *testing.T
	v1     *world.World
	v2     Mount
	v3     string
	v4     string
	v5     string
	v6     error
	v7     []string
	v8     error
	defers []func()
	t10    []string
	t11    []string
}

func (__ractx *_rac98188eaCtx) _rac98188eaStep1() {
	__ractx.v1 = newNamespaceWorld(__ractx.v0, map[string]string{"a.txt": "x\n"})
}
func (__ractx *_rac98188eaCtx) _rac98188eaStep2() {
	__ractx.v2 = testMount()
}
func (__ractx *_rac98188eaCtx) _rac98188eaRangeValue4() {
	__ractx.t10 = []string{"/", "/alice"}
}
func (__ractx *_rac98188eaCtx) _rac98188eaRangeValue7() {
	__ractx.t11 = []string{"cat x", "echo hi > x", "mv a.txt b.txt"}
}
func (__ractx *_rac98188eaCtx) _rac98188eaStep9() {
	_, __ractx.v5, _, __ractx.v6 = runNamespace(__ractx.v0, __ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4)
	wantNotExist(__ractx.v0, __ractx.v6)
}
func (__ractx *_rac98188eaCtx) _rac98188eaCond11() bool {
	return __ractx.v5 != __ractx.v3
}
func (__ractx *_rac98188eaCtx) _rac98188eaStep13() {
	__ractx.v0.Errorf("%s at %q moved cwd to %q", __ractx.v4, __ractx.v3, __ractx.v5)
}
func (__ractx *_rac98188eaCtx) _rac98188eaThen12() {
	__ractx._rac98188eaStep13()
}
func (__ractx *_rac98188eaCtx) _rac98188eaIf10() {
	if __ractx._rac98188eaCond11() {
		__ractx._rac98188eaThen12()
	}
}
func (__ractx *_rac98188eaCtx) _rac98188eaLoop8() {
	__ractx._rac98188eaStep9()
	__ractx._rac98188eaIf10()
}
