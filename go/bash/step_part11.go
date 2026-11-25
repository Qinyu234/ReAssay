package bash

import "errors"

func twoArgs(args []string, message string) (result1 string, result2 string, result3 error) {
	__ractx := &_ra4a008db5Ctx{v0: args, v1: message}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		_ra4a008db5RecoverReturn(value)
	}()
	defer func() {
		_ra4a008db5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4a008db5Ctx struct {
	v0     []string
	v1     string
	t2     string
	t3     string
	t4     error
	defers []func()
}

func (__ractx *_ra4a008db5Ctx) _ra4a008db5Cond2() bool {
	return _raAny(func() bool {
		return len(__ractx.v0) != 2
	}, func() bool {
		return __ractx.v0[0] == ""
	}, func() bool {
		return __ractx.v0[1] == ""
	})
}
func (__ractx *_ra4a008db5Ctx) _ra4a008db5Then3() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = "", "", errors.New(__ractx.v1)
		panic(_ra4a008db5Return)
	}
}
func (__ractx *_ra4a008db5Ctx) _ra4a008db5If1() {
	if __ractx._ra4a008db5Cond2() {
		__ractx._ra4a008db5Then3()
	}
}
func (__ractx *_ra4a008db5Ctx) execute() {
	__ractx._ra4a008db5If1()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v0[0], __ractx.v0[1], nil
		panic(_ra4a008db5Return)
	}
}

var _ra4a008db5Return = &struct{}{}

type _ra4a008db5Loop struct {
	id        int
	breakLoop bool
}

func _ra4a008db5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4a008db5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4a008db5Return {
		panic(value)
	}
}
func _ra4a008db5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4a008db5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4a008db5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4a008db5Loop)
	if !_ra4a008db5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4a008db5LoopMatches(signal _ra4a008db5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4a008db5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
