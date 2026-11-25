package bash

import "reassay/world"

func (__ractx *_ra9f65b7eCtx) execute() {
	__ractx._ra9f65b7eStep1()
	__ractx._ra9f65b7eIf2()
	__ractx._ra9f65b7eRange5()
	{
		__ractx.t1 = true
		panic(_ra9f65b7eReturn)
	}
}

var _ra9f65b7eReturn = &struct{}{}

type _ra9f65b7eLoop struct {
	id        int
	breakLoop bool
}

func _ra9f65b7eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9f65b7eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9f65b7eReturn {
		panic(value)
	}
}
func _ra9f65b7eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9f65b7eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9f65b7eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9f65b7eLoop)
	if !_ra9f65b7eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9f65b7eLoopMatches(signal _ra9f65b7eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9f65b7eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9f65b7eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func childEnv(w *world.World, extra []string) (result1 []string) {
	__ractx := &_ra894a20f2Ctx{v0: w, v1: extra}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra894a20f2RecoverReturn(value)
	}()
	defer func() {
		_ra894a20f2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
