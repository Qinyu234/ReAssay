package bash

import "fmt"

func (__ractx *_ra4e35c500Ctx) _ra4e35c500Switch32() {
	__ractx.t39 = __ractx.v1.kind
	__ractx._ra4e35c500Case110()
}
func (__ractx *_ra4e35c500Ctx) execute() {
	__ractx._ra4e35c500Step1()
	__ractx._ra4e35c500If2()
	__ractx._ra4e35c500If24()
	__ractx._ra4e35c500Step27()
	__ractx._ra4e35c500If28()
	__ractx._ra4e35c500Step31()
	__ractx._ra4e35c500Switch32()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, fmt.Errorf("unregistered step kind %d", __ractx.v1.kind)
		panic(_ra4e35c500Return)
	}
}

var _ra4e35c500Return = &struct{}{}

type _ra4e35c500Loop struct {
	id        int
	breakLoop bool
}

func _ra4e35c500RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4e35c500RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4e35c500Return {
		panic(value)
	}
}
func _ra4e35c500RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4e35c500RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4e35c500RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4e35c500Loop)
	if !_ra4e35c500LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4e35c500LoopMatches(signal _ra4e35c500Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4e35c500All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4e35c500Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func mountStep(m Mount, s *step, cwd, shownPath, shownDst string) (result1 *step, result2 error) {
	__ractx := &_ra7d67df8Ctx{v0: m, v1: s, v2: cwd, v3: shownPath, v4: shownDst}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		_ra7d67df8RecoverReturn(value)
	}()
	defer func() {
		_ra7d67df8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
