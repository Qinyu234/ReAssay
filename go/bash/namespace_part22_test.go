package bash

import (
	"reassay/world"
	"testing"
)

var _rac7e6f74Return = &struct{}{}

type _rac7e6f74Loop struct {
	id        int
	breakLoop bool
}

func _rac7e6f74RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac7e6f74RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac7e6f74Return {
		panic(value)
	}
}
func _rac7e6f74RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac7e6f74RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac7e6f74RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac7e6f74Loop)
	if !_rac7e6f74LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac7e6f74LoopMatches(signal _rac7e6f74Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac7e6f74All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac7e6f74Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCopiesAndMovesCannotLeaveTheMount(t *testing.T) {
	__ractx := &_rad051808bCtx{v0: t}
	defer func() {
		value := recover()
		_rad051808bRecoverReturn(value)
	}()
	defer func() {
		_rad051808bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad051808bCtx struct {
	v0     *testing.T
	v1     *world.World
	v2     Mount
	v3     string
	v4     error
	v5     []string
	defers []func()
	t7     []string
}

func (__ractx *_rad051808bCtx) _rad051808bStep1() {
	__ractx.v1 = newNamespaceWorld(__ractx.v0, map[string]string{"a.txt": "x\n"})
}
func (__ractx *_rad051808bCtx) _rad051808bStep2() {
	__ractx.v2 = testMount()
}
func (__ractx *_rad051808bCtx) _rad051808bRangeValue4() {
	__ractx.t7 = []string{"cp a.txt /etc/b.txt", "mv a.txt /alice/b.txt"}
}
func (__ractx *_rad051808bCtx) _rad051808bStep6() {
	_, _, _, __ractx.v4 = runNamespace(__ractx.v0, __ractx.v1, __ractx.v2, __ractx.v2.Path(), __ractx.v3)
	wantNotExist(__ractx.v0, __ractx.v4)
}
func (__ractx *_rad051808bCtx) _rad051808bLoop5() {
	__ractx._rad051808bStep6()
}
