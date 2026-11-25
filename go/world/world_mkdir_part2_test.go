package world

import "testing"

type _ra7e583ed7Loop struct {
	id        int
	breakLoop bool
}

func _ra7e583ed7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7e583ed7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7e583ed7Return {
		panic(value)
	}
}
func _ra7e583ed7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7e583ed7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7e583ed7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7e583ed7Loop)
	if !_ra7e583ed7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7e583ed7LoopMatches(signal _ra7e583ed7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7e583ed7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7e583ed7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestStateDirIsNotInTheWorld(t *testing.T) {
	__ractx := &_ra367ede8fCtx{v0: t}
	defer func() {
		value := recover()
		_ra367ede8fRecoverReturn(value)
	}()
	defer func() {
		_ra367ede8fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra367ede8fCtx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     []string
	v4     error
	v5     string
	defers []func()
	t7     []string
}

func (__ractx *_ra367ede8fCtx) _ra367ede8fStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fIfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("a.txt", []byte("x"))
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fThen5() {
	__ractx._ra367ede8fStep6()
}
