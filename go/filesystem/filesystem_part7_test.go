package filesystem

import "testing"

func (__ractx *_rab4056c77Ctx) _rab4056c77If22() {
	if __ractx._rab4056c77Cond23() {
		__ractx._rab4056c77Then24()
	}
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Else21() {
	__ractx._rab4056c77If22()
}
func (__ractx *_rab4056c77Ctx) execute() {
	__ractx._rab4056c77Step1()
	__ractx._rab4056c77Step2()
	__ractx._rab4056c77If3()
	__ractx._rab4056c77If8()
	__ractx._rab4056c77If12()
	__ractx._rab4056c77If16()
}

var _rab4056c77Return = &struct{}{}

type _rab4056c77Loop struct {
	id        int
	breakLoop bool
}

func _rab4056c77RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab4056c77RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab4056c77Return {
		panic(value)
	}
}
func _rab4056c77RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab4056c77RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab4056c77RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab4056c77Loop)
	if !_rab4056c77LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab4056c77LoopMatches(signal _rab4056c77Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab4056c77All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab4056c77Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestAccountLayerListsOnlyTheProject(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	reply := runScript(t, manager, "cd .. && ls")
	if reply.Cwd != "/alice" {
		t.Fatalf("cwd = %q, want /alice", reply.Cwd)
	}
	if reply.Output != "proj/\n" {
		t.Fatalf("ls at the account layer = %q, want %q", reply.Output, "proj/\n")
	}
}
func TestAndStopsOnFailure(t *testing.T) {
	__ractx := &_ra29a14dfCtx{v0: t}
	defer func() {
		value := recover()
		_ra29a14dfRecoverReturn(value)
	}()
	defer func() {
		_ra29a14dfRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
