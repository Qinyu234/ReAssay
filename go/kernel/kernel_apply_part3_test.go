package kernel

import (
	"errors"
	"reassay/world"
	"testing"
)

func _rabadffcddRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabadffcddLoop)
	if !_rabadffcddLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabadffcddLoopMatches(signal _rabadffcddLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabadffcddAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabadffcddAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestApplyRefusesAnonymousChange(t *testing.T) {
	k := openK(t)
	_, err := k.Apply(Meta{}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("x")}})
	if !errors.Is(err, ErrNoActor) {
		t.Fatalf("an anonymous change should be rejected, got %v", err)
	}
}
