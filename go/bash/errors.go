package bash

import "strings"

func HideHostRoot(err error, root string) (result1 error) {
	__ractx := &_rae8d65704Ctx{v0: err, v1: root}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rae8d65704RecoverReturn(value)
	}()
	defer func() {
		_rae8d65704RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae8d65704Ctx struct {
	v0     error
	v1     string
	t2     error
	defers []func()
}

func (__ractx *_rae8d65704Ctx) _rae8d65704Cond2() bool {
	return _raAny(func() bool {
		return __ractx.v0 == nil
	}, func() bool {
		return __ractx.v1 == ""
	}, func() bool {
		return !strings.Contains(__ractx.v0.Error(), __ractx.v1)
	})
}
func (__ractx *_rae8d65704Ctx) _rae8d65704Then3() {
	{
		__ractx.t2 = __ractx.v0
		panic(_rae8d65704Return)
	}
}
func (__ractx *_rae8d65704Ctx) _rae8d65704If1() {
	if __ractx._rae8d65704Cond2() {
		__ractx._rae8d65704Then3()
	}
}
func (__ractx *_rae8d65704Ctx) execute() {
	__ractx._rae8d65704If1()
	{
		__ractx.t2 = hiddenPathError{err: __ractx.v0, root: __ractx.v1}
		panic(_rae8d65704Return)
	}
}

var _rae8d65704Return = &struct{}{}

type _rae8d65704Loop struct {
	id        int
	breakLoop bool
}

func _rae8d65704RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae8d65704RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae8d65704Return {
		panic(value)
	}
}
func _rae8d65704RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae8d65704RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae8d65704RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae8d65704Loop)
	if !_rae8d65704LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae8d65704LoopMatches(signal _rae8d65704Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae8d65704All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae8d65704Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
