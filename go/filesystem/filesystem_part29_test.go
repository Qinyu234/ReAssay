package filesystem

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra3dedb313Ctx) execute() {
	__ractx._ra3dedb313Step1()
	__ractx._ra3dedb313Step2()
	__ractx._ra3dedb313Range3()
	__ractx._ra3dedb313Step11()
	__ractx._ra3dedb313If12()
	__ractx._ra3dedb313If16()
}

var _ra3dedb313Return = &struct{}{}

type _ra3dedb313Loop struct {
	id        int
	breakLoop bool
}

func _ra3dedb313RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3dedb313RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3dedb313Return {
		panic(value)
	}
}
func _ra3dedb313RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3dedb313RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3dedb313RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3dedb313Loop)
	if !_ra3dedb313LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3dedb313LoopMatches(signal _ra3dedb313Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3dedb313All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3dedb313Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSedSubstituteAndUndo(t *testing.T) {
	__ractx := &_ra9de7804eCtx{v0: t}
	defer func() {
		value := recover()
		_ra9de7804eRecoverReturn(value)
	}()
	defer func() {
		_ra9de7804eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9de7804eCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     string
	v5     error
	v6     string
	defers []func()
}

func (__ractx *_ra9de7804eCtx) _ra9de7804eStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, map[string]string{"a.txt": "one\ntwo\nthree\n"})
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eStep2() {
	runScript(__ractx.v0, __ractx.v1, "sed -i s/two/TWO/ a.txt")
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eCond4() bool {
	return __ractx.v4 != "one\nTWO\nthree\n"
}
