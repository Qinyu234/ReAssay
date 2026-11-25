package auth

import "testing"

func (__ractx *_ra4be262d0Ctx) _ra4be262d0Cond11() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra4be262d0Ctx) _ra4be262d0IfInit12() {
	_, __ractx.v4 = Grant(Options{MaxBytes: -1, MaxAtoms: -1})
}
func (__ractx *_ra4be262d0Ctx) _ra4be262d0Step14() {
	__ractx.v0.Fatalf("Grant should accept -1 (no limit): %v", __ractx.v4)
}
func (__ractx *_ra4be262d0Ctx) _ra4be262d0Then13() {
	__ractx._ra4be262d0Step14()
}
func (__ractx *_ra4be262d0Ctx) _ra4be262d0If10() {
	__ractx._ra4be262d0IfInit12()
	if __ractx._ra4be262d0Cond11() {
		__ractx._ra4be262d0Then13()
	}
}
func (__ractx *_ra4be262d0Ctx) execute() {
	__ractx._ra4be262d0Step1()
	__ractx._ra4be262d0Range2()
	__ractx._ra4be262d0If10()
}

var _ra4be262d0Return = &struct{}{}

type _ra4be262d0Loop struct {
	id        int
	breakLoop bool
}

func _ra4be262d0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4be262d0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4be262d0Return {
		panic(value)
	}
}
func _ra4be262d0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4be262d0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4be262d0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4be262d0Loop)
	if !_ra4be262d0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4be262d0LoopMatches(signal _ra4be262d0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4be262d0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4be262d0Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestUnlimitedBudgetGrantsWriteAndExec(t *testing.T) {
	r := mustGrant(t, Options{Read: []string{"**"}, Write: []string{"**"},
		Exec: []string{"git"}, MaxBytes: -1, MaxAtoms: -1})
	assertAllowed(t, r.AllowsWrite("a/b.txt"), "unlimited write budget writes a/b.txt")
	assertAllowed(t, r.AllowsExec("git"), "unlimited atom budget executes git")
	if r.MaxBytes() != -1 || r.MaxAtoms() != -1 {
		t.Fatalf("getter should return -1, got %d/%d", r.MaxBytes(), r.MaxAtoms())
	}
}
