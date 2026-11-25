package filesystem

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra835f1f93Ctx) _ra835f1f93Step10() {
	__ractx.v0.Fatalf("read atom should not be recorded: %+v", __ractx.v2.Atoms)
}
func (__ractx *_ra835f1f93Ctx) _ra835f1f93Then9() {
	__ractx._ra835f1f93Step10()
}
func (__ractx *_ra835f1f93Ctx) _ra835f1f93If7() {
	if __ractx._ra835f1f93Cond8() {
		__ractx._ra835f1f93Then9()
	}
}
func (__ractx *_ra835f1f93Ctx) execute() {
	__ractx._ra835f1f93Step1()
	__ractx._ra835f1f93Step2()
	__ractx._ra835f1f93If3()
	__ractx._ra835f1f93If7()
}

var _ra835f1f93Return = &struct{}{}

type _ra835f1f93Loop struct {
	id        int
	breakLoop bool
}

func _ra835f1f93RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra835f1f93RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra835f1f93Return {
		panic(value)
	}
}
func _ra835f1f93RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra835f1f93RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra835f1f93RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra835f1f93Loop)
	if !_ra835f1f93LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra835f1f93LoopMatches(signal _ra835f1f93Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra835f1f93All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra835f1f93Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestParseErrorLeavesWorldUntouched(t *testing.T) {
	__ractx := &_ra3f29327bCtx{v0: t}
	defer func() {
		value := recover()
		_ra3f29327bRecoverReturn(value)
	}()
	defer func() {
		_ra3f29327bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra3f29327bCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     Reply
	v5     bool
	v6     []world.Record
	defers []func()
}
