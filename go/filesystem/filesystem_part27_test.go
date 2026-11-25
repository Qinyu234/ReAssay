package filesystem

import "testing"

func (__ractx *_ra57dfa605Ctx) _ra57dfa605Cond15() bool {
	return __ractx.v6 != "a\n"
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605IfInit16() {
	__ractx.v6 = readFile(__ractx.v0, __ractx.v2, "a.txt")
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605Step18() {
	__ractx.v0.Fatalf("after undo: %q", __ractx.v6)
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605Then17() {
	__ractx._ra57dfa605Step18()
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605If14() {
	__ractx._ra57dfa605IfInit16()
	if __ractx._ra57dfa605Cond15() {
		__ractx._ra57dfa605Then17()
	}
}
func (__ractx *_ra57dfa605Ctx) execute() {
	__ractx._ra57dfa605Step1()
	__ractx._ra57dfa605Step2()
	__ractx._ra57dfa605If3()
	__ractx._ra57dfa605Step8()
	__ractx._ra57dfa605If9()
	__ractx._ra57dfa605If14()
}

var _ra57dfa605Return = &struct{}{}

type _ra57dfa605Loop struct {
	id        int
	breakLoop bool
}

func _ra57dfa605RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra57dfa605RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra57dfa605Return {
		panic(value)
	}
}
func _ra57dfa605RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra57dfa605RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra57dfa605RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra57dfa605Loop)
	if !_ra57dfa605LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra57dfa605LoopMatches(signal _ra57dfa605Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra57dfa605All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra57dfa605Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestMkdirParents(t *testing.T) {
	__ractx := &_ra3dedb313Ctx{v0: t}
	defer func() {
		value := recover()
		_ra3dedb313RecoverReturn(value)
	}()
	defer func() {
		_ra3dedb313RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
