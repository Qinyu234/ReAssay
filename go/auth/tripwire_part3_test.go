package auth

import "testing"

func _rac8e6f9daRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac8e6f9daRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac8e6f9daReturn {
		panic(value)
	}
}
func _rac8e6f9daRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac8e6f9daRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac8e6f9daRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac8e6f9daLoop)
	if !_rac8e6f9daLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac8e6f9daLoopMatches(signal _rac8e6f9daLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac8e6f9daAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac8e6f9daAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestTripwireSelfTest(t *testing.T) {
	if hits := tripwireFind("auth.Grant(\"root\")\nvar escalate = auth.Grant\nauth.Attenuate(p)"); len(hits) != 2 {
		t.Fatalf("expected exactly 2 matching Grant lines, got: %v", hits)
	}
}
