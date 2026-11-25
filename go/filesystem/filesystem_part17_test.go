package filesystem

import "testing"

func _raa96f52eeRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa96f52eeRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa96f52eeReturn {
		panic(value)
	}
}
func _raa96f52eeRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa96f52eeRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa96f52eeRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa96f52eeLoop)
	if !_raa96f52eeLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa96f52eeLoopMatches(signal _raa96f52eeLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa96f52eeAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa96f52eeAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestReadsSeeEarlierWritesInTheSameCall(t *testing.T) {
	__ractx := &_ra835f1f93Ctx{v0: t}
	defer func() {
		value := recover()
		_ra835f1f93RecoverReturn(value)
	}()
	defer func() {
		_ra835f1f93RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra835f1f93Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     Reply
	defers []func()
}

func (__ractx *_ra835f1f93Ctx) _ra835f1f93Step1() {
	__ractx.v1, _, _ = newManager(__ractx.v0, nil)
}
func (__ractx *_ra835f1f93Ctx) _ra835f1f93Step2() {
	__ractx.v2 = runScript(__ractx.v0, __ractx.v1, "echo one > a.txt && cat a.txt")
}
func (__ractx *_ra835f1f93Ctx) _ra835f1f93Cond4() bool {
	return __ractx.v2.Output != "one\n"
}
func (__ractx *_ra835f1f93Ctx) _ra835f1f93Step6() {
	__ractx.v0.Fatalf("output = %q", __ractx.v2.Output)
}
func (__ractx *_ra835f1f93Ctx) _ra835f1f93Then5() {
	__ractx._ra835f1f93Step6()
}
func (__ractx *_ra835f1f93Ctx) _ra835f1f93If3() {
	if __ractx._ra835f1f93Cond4() {
		__ractx._ra835f1f93Then5()
	}
}
func (__ractx *_ra835f1f93Ctx) _ra835f1f93Cond8() bool {
	return len(__ractx.v2.Atoms) != 2 || __ractx.v2.Atoms[1].Seq != 0
}
