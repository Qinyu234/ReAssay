package filesystem

import "testing"

func (__ractx *_ra72046939Ctx) execute() {
	__ractx._ra72046939Step1()
	__ractx._ra72046939Step2()
	__ractx._ra72046939If3()
	__ractx._ra72046939If8()
	__ractx._ra72046939If12()
	__ractx._ra72046939If17()
	__ractx._ra72046939If22()
	__ractx._ra72046939If27()
}

var _ra72046939Return = &struct{}{}

type _ra72046939Loop struct {
	id        int
	breakLoop bool
}

func _ra72046939RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra72046939RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra72046939Return {
		panic(value)
	}
}
func _ra72046939RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra72046939RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra72046939RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra72046939Loop)
	if !_ra72046939LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra72046939LoopMatches(signal _ra72046939Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra72046939All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra72046939Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCdClampsAtVirtualRootAndRefusesOutside(t *testing.T) {
	__ractx := &_raa96f52eeCtx{v0: t}
	defer func() {
		value := recover()
		_raa96f52eeRecoverReturn(value)
	}()
	defer func() {
		_raa96f52eeRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa96f52eeCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     Reply
	defers []func()
}

func (__ractx *_raa96f52eeCtx) _raa96f52eeStep1() {
	__ractx.v1, _, _ = newManager(__ractx.v0, nil)
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeStep2() {
	__ractx.v2 = runScript(__ractx.v0, __ractx.v1, "cd ..")
}
func (__ractx *_raa96f52eeCtx) _raa96f52eeCond4() bool {
	return __ractx.v2.Cwd != "/alice"
}
