package bash

import (
	"reflect"
	"testing"
)

func (__ractx *_rac0934763Ctx) _rac0934763Range21() {
	__ractx._rac0934763RangeValue22()
	for _, __ractx.v8 = range __ractx.t13 {
		if _rac0934763RunLoop(1, func() {
			__ractx._rac0934763Loop23()
		}) {
			return
		}
	}
}
func (__ractx *_rac0934763Ctx) execute() {
	__ractx._rac0934763Step1()
	__ractx._rac0934763If2()
	__ractx._rac0934763Step6()
	__ractx._rac0934763If7()
	__ractx._rac0934763If11()
	__ractx._rac0934763If16()
	__ractx._rac0934763Range21()
}

var _rac0934763Return = &struct{}{}

type _rac0934763Loop struct {
	id        int
	breakLoop bool
}

func _rac0934763RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac0934763RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac0934763Return {
		panic(value)
	}
}
func _rac0934763RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac0934763RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac0934763RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac0934763Loop)
	if !_rac0934763LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac0934763LoopMatches(signal _rac0934763Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac0934763All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac0934763Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestParseSedScripts(t *testing.T) {
	step, err := parseLine("sed -i -e 's/a/b/' -e '2d' a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"s/a/b/", "2d"}; !reflect.DeepEqual(step.scripts, want) {
		t.Fatalf("scripts = %v, want %v", step.scripts, want)
	}
}
func TestRedirectNeedsExistingParent(t *testing.T) {
	__ractx := &_ra658bad95Ctx{v0: t}
	defer func() {
		value := recover()
		_ra658bad95RecoverReturn(value)
	}()
	defer func() {
		_ra658bad95RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
