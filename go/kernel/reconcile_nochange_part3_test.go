package kernel

import (
	"errors"
	"testing"
)

func _ra40cc0063RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra40cc0063Return {
		panic(value)
	}
}
func _ra40cc0063RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra40cc0063RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra40cc0063RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra40cc0063Loop)
	if !_ra40cc0063LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra40cc0063LoopMatches(signal _ra40cc0063Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra40cc0063All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra40cc0063Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestReconcileRefusesAnonymous(t *testing.T) {
	k := openK(t)
	if _, err := k.Reconcile(Meta{}); !errors.Is(err, ErrNoActor) {
		t.Fatalf("anonymous reconcile should be rejected, got %v", err)
	}
}
