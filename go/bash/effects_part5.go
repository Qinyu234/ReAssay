package bash

import "reassay/world"

var _ra3ab42009Return = &struct{}{}

type _ra3ab42009Loop struct {
	id        int
	breakLoop bool
}

func _ra3ab42009RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3ab42009RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3ab42009Return {
		panic(value)
	}
}
func _ra3ab42009RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3ab42009RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3ab42009RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3ab42009Loop)
	if !_ra3ab42009LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3ab42009LoopMatches(signal _ra3ab42009Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3ab42009All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3ab42009Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func effectFor(program string, args []string, cwd string, before, after resourceState) (result1 []world.Effect) {
	__ractx := &_ra90f58311Ctx{v0: program, v1: args, v2: cwd, v3: before, v4: after}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		_ra90f58311RecoverReturn(value)
	}()
	defer func() {
		_ra90f58311RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra90f58311Ctx struct {
	v0     string
	v1     []string
	v2     string
	v3     resourceState
	v4     resourceState
	t5     []world.Effect
	v6     string
	v7     bool
	v8     string
	v9     []world.Effect
	defers []func()
	t11    string
}

func (__ractx *_ra90f58311Ctx) _ra90f58311Step1() {
	__ractx.v6, __ractx.v7 = effectKind(__ractx.v0)
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Cond3() bool {
	return !__ractx.v7
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Then4() {
	{
		__ractx.t5 = nil
		panic(_ra90f58311Return)
	}
}
