package world

import "testing"

func _ra4c988683RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4c988683Return {
		panic(value)
	}
}
func _ra4c988683RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4c988683RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4c988683RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4c988683Loop)
	if !_ra4c988683LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4c988683LoopMatches(signal _ra4c988683Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4c988683All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4c988683Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestEffectUndoRefuses(t *testing.T) {
	w := tempWorld(t)
	pair, err := EffectPair(Effect{Tier: 1, Resource: "git",
		Identity: "head-old", Before: "head-old", After: "head-new", Compensation: "git -C . reset --hard head-old"})
	if err != nil {
		t.Fatal(err)
	}
	err = pair.Inverse.Apply(w)
	if err == nil {
		t.Fatal("ext.effect_undo unexpectedly succeeded: it must not perform any action")
	}
	requireIrreversibleEffect(t, err, "head-old", "git -C . reset --hard head-old", "no byte-level inverse")
}
