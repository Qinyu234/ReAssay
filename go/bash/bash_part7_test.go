package bash

import (
	"context"
	"reassay/world"
	"testing"
)

func _ra658bad95RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra658bad95RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra658bad95RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra658bad95Loop)
	if !_ra658bad95LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra658bad95LoopMatches(signal _ra658bad95Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra658bad95All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra658bad95Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func runOne(t *testing.T, w *world.World, line string) (int, []world.Pair, error) {
	t.Helper()
	script, err := ParseScript(line)
	if err != nil {
		t.Fatalf("ParseScript(%q): %v", line, err)
	}
	if len(script.Atoms) != 1 {
		t.Fatalf("%q parsed into %d atoms", line, len(script.Atoms))
	}
	_, exit, pairs, _, err := Run(context.Background(), w, script.Atoms[0], testMount().Path(), testMount())
	return exit, pairs, err
}
func TestTouchNeedsExistingParent(t *testing.T) {
	__ractx := &_ra59407b54Ctx{v0: t}
	defer func() {
		value := recover()
		_ra59407b54RecoverReturn(value)
	}()
	defer func() {
		_ra59407b54RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra59407b54Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     int
	v4     []world.Pair
	v5     bool
	v6     []string
	defers []func()
}

func (__ractx *_ra59407b54Ctx) _ra59407b54Step1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Then4() {
	__ractx._ra59407b54Step5()
}
func (__ractx *_ra59407b54Ctx) _ra59407b54If2() {
	if __ractx._ra59407b54Cond3() {
		__ractx._ra59407b54Then4()
	}
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Step6() {
	__ractx.v3, __ractx.v4, __ractx.v2 = runOne(__ractx.v0, __ractx.v1, "touch a/b")
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Cond8() bool {
	return __ractx.v2 == nil
}
