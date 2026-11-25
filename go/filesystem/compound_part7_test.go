package filesystem

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1If26() {
	if __ractx._ra6d8c1ae1Cond27() {
		__ractx._ra6d8c1ae1Then28()
	}
}
func (__ractx *_ra6d8c1ae1Ctx) execute() {
	__ractx._ra6d8c1ae1Step1()
	__ractx._ra6d8c1ae1Step2()
	__ractx._ra6d8c1ae1If3()
	__ractx._ra6d8c1ae1If7()
	__ractx._ra6d8c1ae1If11()
	__ractx._ra6d8c1ae1Step15()
	__ractx._ra6d8c1ae1If16()
	__ractx._ra6d8c1ae1Step21()
	__ractx._ra6d8c1ae1If22()
	__ractx._ra6d8c1ae1If26()
}

var _ra6d8c1ae1Return = &struct{}{}

type _ra6d8c1ae1Loop struct {
	id        int
	breakLoop bool
}

func _ra6d8c1ae1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6d8c1ae1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6d8c1ae1Return {
		panic(value)
	}
}
func _ra6d8c1ae1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6d8c1ae1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6d8c1ae1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6d8c1ae1Loop)
	if !_ra6d8c1ae1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6d8c1ae1LoopMatches(signal _ra6d8c1ae1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6d8c1ae1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6d8c1ae1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestBraceGroupLeaksCwd(t *testing.T) {
	__ractx := &_ra7fc019e6Ctx{v0: t}
	defer func() {
		value := recover()
		_ra7fc019e6RecoverReturn(value)
	}()
	defer func() {
		_ra7fc019e6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7fc019e6Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     Reply
	v4     string
	v5     error
	defers []func()
}

func (__ractx *_ra7fc019e6Ctx) _ra7fc019e6Step1() {
	__ractx.v1, __ractx.v2, _ = newManager(__ractx.v0, nil)
}
