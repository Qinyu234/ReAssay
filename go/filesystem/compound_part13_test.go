package filesystem

import (
	"reassay/world"
	"testing"
)

func _ra64240a96RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra64240a96RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra64240a96RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra64240a96Loop)
	if !_ra64240a96LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra64240a96LoopMatches(signal _ra64240a96Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra64240a96All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra64240a96Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestUndoGroupRevertsEveryAtomInSubshell(t *testing.T) {
	__ractx := &_rafbc89e75Ctx{v0: t}
	defer func() {
		value := recover()
		_rafbc89e75RecoverReturn(value)
	}()
	defer func() {
		_rafbc89e75RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rafbc89e75Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     Reply
	v5     []world.Record
	v6     error
	v7     world.Record
	v8     int
	v9     string
	v10    bool
	defers []func()
	t12    []world.Record
	t13    []string
}

func (__ractx *_rafbc89e75Ctx) _rafbc89e75Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, nil)
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Step2() {
	__ractx.v4 = runScript(__ractx.v0, __ractx.v1, "( echo a > x.txt; echo b > y.txt )")
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Step3() {
	__ractx.v5, __ractx.v6 = __ractx.v3.Records()
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Cond5() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Step7() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Then6() {
	__ractx._rafbc89e75Step7()
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75If4() {
	if __ractx._rafbc89e75Cond5() {
		__ractx._rafbc89e75Then6()
	}
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Cond9() bool {
	return len(__ractx.v5) != 2
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Step11() {
	__ractx.v0.Fatalf("records = %d, want 2", len(__ractx.v5))
}
