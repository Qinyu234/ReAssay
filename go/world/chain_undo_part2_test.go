package world

import "testing"

func (__ractx *_ra1d1aaad1Ctx) execute() {
	__ractx._ra1d1aaad1Step1()
	__ractx._ra1d1aaad1If2()
	__ractx._ra1d1aaad1If6()
	__ractx._ra1d1aaad1Step11()
	__ractx._ra1d1aaad1If12()
}

var _ra1d1aaad1Return = &struct{}{}

type _ra1d1aaad1Loop struct {
	id        int
	breakLoop bool
}

func _ra1d1aaad1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1d1aaad1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1d1aaad1Return {
		panic(value)
	}
}
func _ra1d1aaad1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1d1aaad1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1d1aaad1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1d1aaad1Loop)
	if !_ra1d1aaad1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1d1aaad1LoopMatches(signal _ra1d1aaad1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1d1aaad1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1d1aaad1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestTailSeesUndoKind(t *testing.T) {
	__ractx := &_raff28f11cCtx{v0: t}
	defer func() {
		value := recover()
		_raff28f11cRecoverReturn(value)
	}()
	defer func() {
		_raff28f11cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raff28f11cCtx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     bool
	v5     error
	v6     Record
	v7     bool
	v8     error
	defers []func()
}

func (__ractx *_raff28f11cCtx) _raff28f11cStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_raff28f11cCtx) _raff28f11cCond3() bool {
	return __ractx.v3 != nil
}
