package bash

import (
	"reassay/world"
	"testing"
)

func _raccb94b9aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raccb94b9aLoop)
	if !_raccb94b9aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raccb94b9aLoopMatches(signal _raccb94b9aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raccb94b9aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raccb94b9aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestExternalOutputHidesHostRoot(t *testing.T) {
	__ractx := &_raa1a50c4cCtx{v0: t}
	defer func() {
		value := recover()
		_raa1a50c4cRecoverReturn(value)
	}()
	defer func() {
		_raa1a50c4cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa1a50c4cCtx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     []string
	v4     string
	v5     int
	v6     []world.Pair
	defers []func()
}

func (__ractx *_raa1a50c4cCtx) _raa1a50c4cStep1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cStep5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cThen4() {
	__ractx._raa1a50c4cStep5()
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cIf2() {
	if __ractx._raa1a50c4cCond3() {
		__ractx._raa1a50c4cThen4()
	}
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cStep6() {
	__ractx.v3 = cwdCommand()
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cCond8() bool {
	return len(__ractx.v3) == 0
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cStep10() {
	__ractx.v0.Skip("this environment has no external program that prints cwd (cmd/pwd)")
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cThen9() {
	__ractx._raa1a50c4cStep10()
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cIf7() {
	if __ractx._raa1a50c4cCond8() {
		__ractx._raa1a50c4cThen9()
	}
}
func (__ractx *_raa1a50c4cCtx) _raa1a50c4cStep11() {
	stubFingerprints(__ractx.v0, "SAME")
}
