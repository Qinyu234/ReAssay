package bash

import (
	"reassay/world"
	"testing"
)

func _ra1ca5efd6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1ca5efd6Return {
		panic(value)
	}
}
func _ra1ca5efd6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1ca5efd6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1ca5efd6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1ca5efd6Loop)
	if !_ra1ca5efd6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1ca5efd6LoopMatches(signal _ra1ca5efd6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1ca5efd6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1ca5efd6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPwdAtMountIsVirtual(t *testing.T) {
	__ractx := &_rafaf2da23Ctx{v0: t}
	defer func() {
		value := recover()
		_rafaf2da23RecoverReturn(value)
	}()
	defer func() {
		_rafaf2da23RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rafaf2da23Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     Mount
	v3     string
	v4     string
	v5     int
	v6     error
	defers []func()
}

func (__ractx *_rafaf2da23Ctx) _rafaf2da23Step1() {
	__ractx.v1 = newNamespaceWorld(__ractx.v0, nil)
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Step2() {
	__ractx.v2 = testMount()
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Step3() {
	__ractx.v3, __ractx.v4, __ractx.v5, __ractx.v6 = runNamespace(__ractx.v0,
		__ractx.v1, __ractx.v2, __ractx.v2.Path(), "pwd")
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Cond5() bool {
	return __ractx.v6 != nil || __ractx.v5 != 0
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Step7() {
	__ractx.v0.Fatalf("exit = %d, err = %v", __ractx.v5, __ractx.v6)
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Then6() {
	__ractx._rafaf2da23Step7()
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23If4() {
	if __ractx._rafaf2da23Cond5() {
		__ractx._rafaf2da23Then6()
	}
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Cond9() bool {
	return __ractx.v3 != __ractx.v2.Path()+"\n"
}
