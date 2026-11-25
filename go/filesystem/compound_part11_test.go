package filesystem

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra85ee1307Ctx) _ra85ee1307If27() {
	if __ractx._ra85ee1307Cond28() {
		__ractx._ra85ee1307Then29()
	}
}
func (__ractx *_ra85ee1307Ctx) execute() {
	__ractx._ra85ee1307Step1()
	__ractx._ra85ee1307Step2()
	__ractx._ra85ee1307If3()
	__ractx._ra85ee1307If7()
	__ractx._ra85ee1307Step12()
	__ractx._ra85ee1307If13()
	__ractx._ra85ee1307If17()
	__ractx._ra85ee1307If22()
	__ractx._ra85ee1307Step26()
	__ractx._ra85ee1307If27()
}

var _ra85ee1307Return = &struct{}{}

type _ra85ee1307Loop struct {
	id        int
	breakLoop bool
}

func _ra85ee1307RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra85ee1307RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra85ee1307Return {
		panic(value)
	}
}
func _ra85ee1307RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra85ee1307RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra85ee1307RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra85ee1307Loop)
	if !_ra85ee1307LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra85ee1307LoopMatches(signal _ra85ee1307Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra85ee1307All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra85ee1307Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSkippedGroupMarkerIsTransparent(t *testing.T) {
	__ractx := &_ra64240a96Ctx{v0: t}
	defer func() {
		value := recover()
		_ra64240a96RecoverReturn(value)
	}()
	defer func() {
		_ra64240a96RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra64240a96Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     Reply
	v4     bool
	v5     string
	v6     error
	defers []func()
}

func (__ractx *_ra64240a96Ctx) _ra64240a96Step1() {
	__ractx.v1, __ractx.v2, _ = newManager(__ractx.v0, nil)
}
