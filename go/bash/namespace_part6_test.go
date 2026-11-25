package bash

import (
	"reassay/world"
	"testing"
)

func (__ractx *_rad41e037fCtx) execute() {
	__ractx._rad41e037fStep1()
	__ractx._rad41e037fStep2()
	__ractx._rad41e037fStep3()
	__ractx._rad41e037fIf4()
	__ractx._rad41e037fIf8()
	__ractx._rad41e037fIf12()
	__ractx._rad41e037fStep16()
	__ractx._rad41e037fIf17()
	__ractx._rad41e037fIf21()
	__ractx._rad41e037fIf25()
}

var _rad41e037fReturn = &struct{}{}

type _rad41e037fLoop struct {
	id        int
	breakLoop bool
}

func _rad41e037fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad41e037fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad41e037fReturn {
		panic(value)
	}
}
func _rad41e037fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad41e037fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad41e037fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad41e037fLoop)
	if !_rad41e037fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad41e037fLoopMatches(signal _rad41e037fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad41e037fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad41e037fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestMountPointShowsRealFiles(t *testing.T) {
	__ractx := &_ra1ca5efd6Ctx{v0: t}
	defer func() {
		value := recover()
		_ra1ca5efd6RecoverReturn(value)
	}()
	defer func() {
		_ra1ca5efd6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1ca5efd6Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     Mount
	v3     string
	v4     string
	v5     error
	defers []func()
}

func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Step1() {
	__ractx.v1 = newNamespaceWorld(__ractx.v0, map[string]string{"a.txt": "one\n", "d/b.txt": "two\n"})
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Step2() {
	__ractx.v2 = testMount()
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Step3() {
	__ractx.v3, __ractx.v4, _, __ractx.v5 = runNamespace(__ractx.v0,
		__ractx.v1, __ractx.v2, "/", "cd /alice/proj ; ls ; pwd")
}
