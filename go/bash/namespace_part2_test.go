package bash

import (
	"reassay/world"
	"strings"
	"testing"
)

func (__ractx *_ra969dc567Ctx) _ra969dc567Range7() {
	__ractx._ra969dc567RangeValue8()
	for _, __ractx.v13 = range __ractx.t19 {
		if _ra969dc567RunLoop(1, func() {
			__ractx._ra969dc567Loop9()
		}) {
			return
		}
	}
}
func (__ractx *_ra969dc567Ctx) execute() {
	__ractx._ra969dc567Step1()
	__ractx._ra969dc567If2()
	{
		__ractx.v11 = *new(strings.Builder)
	}
	__ractx._ra969dc567Step6()
	__ractx._ra969dc567Range7()
	{
		__ractx.t5, __ractx.t6, __ractx.t7, __ractx.t8 = __ractx.v11.String(), __ractx.v3, __ractx.v12, nil
		panic(_ra969dc567Return)
	}
}

var _ra969dc567Return = &struct{}{}

type _ra969dc567Loop struct {
	id        int
	breakLoop bool
}

func _ra969dc567RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra969dc567RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra969dc567Return {
		panic(value)
	}
}
func _ra969dc567RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra969dc567RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra969dc567RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra969dc567Loop)
	if !_ra969dc567LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra969dc567LoopMatches(signal _ra969dc567Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra969dc567All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra969dc567Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func newNamespaceWorld(t *testing.T, files map[string]string) (result1 *world.World) {
	__ractx := &_ra2c76cb6bCtx{v0: t, v1: files}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra2c76cb6bRecoverReturn(value)
	}()
	defer func() {
		_ra2c76cb6bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
