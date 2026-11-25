package filesystem

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cThen19() {
	__ractx._ra53dc6b2cStep20()
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cIf16() {
	__ractx._ra53dc6b2cIfInit18()
	if __ractx._ra53dc6b2cCond17() {
		__ractx._ra53dc6b2cThen19()
	}
}
func (__ractx *_ra53dc6b2cCtx) execute() {
	__ractx._ra53dc6b2cStep1()
	__ractx._ra53dc6b2cStep2()
	__ractx._ra53dc6b2cIf3()
	__ractx._ra53dc6b2cIf7()
	__ractx._ra53dc6b2cIf11()
	__ractx._ra53dc6b2cIf16()
}

var _ra53dc6b2cReturn = &struct{}{}

type _ra53dc6b2cLoop struct {
	id        int
	breakLoop bool
}

func _ra53dc6b2cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra53dc6b2cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra53dc6b2cReturn {
		panic(value)
	}
}
func _ra53dc6b2cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra53dc6b2cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra53dc6b2cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra53dc6b2cLoop)
	if !_ra53dc6b2cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra53dc6b2cLoopMatches(signal _ra53dc6b2cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra53dc6b2cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra53dc6b2cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestEditRefusesDuplicateText(t *testing.T) {
	__ractx := &_raddc89e1fCtx{v0: t}
	defer func() {
		value := recover()
		_raddc89e1fRecoverReturn(value)
	}()
	defer func() {
		_raddc89e1fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raddc89e1fCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     Reply
	v5     string
	v6     []world.Record
	defers []func()
}

func (__ractx *_raddc89e1fCtx) _raddc89e1fStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, map[string]string{"a.txt": "x x"})
}
