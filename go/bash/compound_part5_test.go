package bash

import "testing"

func _ra9acea2cdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9acea2cdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9acea2cdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9acea2cdLoop)
	if !_ra9acea2cdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9acea2cdLoopMatches(signal _ra9acea2cdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9acea2cdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9acea2cdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestBangParsesOnlyAtCommandHead(t *testing.T) {
	__ractx := &_ra50b9d0a6Ctx{v0: t}
	defer func() {
		value := recover()
		_ra50b9d0a6RecoverReturn(value)
	}()
	defer func() {
		_ra50b9d0a6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra50b9d0a6Ctx struct {
	v0     *testing.T
	v1     []Atom
	defers []func()
}

func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Step1() {
	__ractx.v1 = parseAtoms(__ractx.v0, "! cat missing.txt")
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Cond3() bool {
	return len(__ractx.v1) != 1 || !__ractx.v1[0].negate
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Step5() {
	__ractx.v0.Fatalf("negate = %v", __ractx.v1[0].negate)
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Then4() {
	__ractx._ra50b9d0a6Step5()
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6If2() {
	if __ractx._ra50b9d0a6Cond3() {
		__ractx._ra50b9d0a6Then4()
	}
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Cond7() bool {
	return __ractx.v1[0].Text != "! cat missing.txt"
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Step9() {
	__ractx.v0.Fatalf("text = %q", __ractx.v1[0].Text)
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Then8() {
	__ractx._ra50b9d0a6Step9()
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6If6() {
	if __ractx._ra50b9d0a6Cond7() {
		__ractx._ra50b9d0a6Then8()
	}
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Step10() {
	__ractx.v1 = parseAtoms(__ractx.v0, "echo hi!")
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Cond12() bool {
	return __ractx.v1[0].negate || __ractx.v1[0].Text != "echo hi!"
}
