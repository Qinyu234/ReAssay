package bash

import "reassay/world"

func _raa820e406RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa820e406Loop)
	if !_raa820e406LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa820e406LoopMatches(signal _raa820e406Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa820e406All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa820e406Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func externalReadOnly(program string, argv []string) bool {
	if Toolchain(program) {
		return false
	}
	if _, ok := effectKind(program); !ok {
		return false
	}
	return effectReadOnly(program, argv)
}
func externalEffects(text string, argv []string) (result1 []world.Op) {
	__ractx := &_raee7fd936Ctx{v0: text, v1: argv}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_raee7fd936RecoverReturn(value)
	}()
	defer func() {
		_raee7fd936RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raee7fd936Ctx struct {
	v0     string
	v1     []string
	t2     []world.Op
	v3     string
	v4     bool
	v5     string
	defers []func()
}

func (__ractx *_raee7fd936Ctx) _raee7fd936Cond2() bool {
	return len(__ractx.v1) == 0
}
func (__ractx *_raee7fd936Ctx) _raee7fd936Then3() {
	{
		__ractx.t2 = nil
		panic(_raee7fd936Return)
	}
}
func (__ractx *_raee7fd936Ctx) _raee7fd936If1() {
	if __ractx._raee7fd936Cond2() {
		__ractx._raee7fd936Then3()
	}
}
func (__ractx *_raee7fd936Ctx) _raee7fd936Step4() {
	__ractx.v3 = __ractx.v1[0]
}
func (__ractx *_raee7fd936Ctx) _raee7fd936Cond6() bool {
	return Toolchain(__ractx.v3)
}
func (__ractx *_raee7fd936Ctx) _raee7fd936Then7() {
	{
		__ractx.t2 = nil
		panic(_raee7fd936Return)
	}
}
func (__ractx *_raee7fd936Ctx) _raee7fd936If5() {
	if __ractx._raee7fd936Cond6() {
		__ractx._raee7fd936Then7()
	}
}
func (__ractx *_raee7fd936Ctx) _raee7fd936Cond9() bool {
	return !__ractx.v4
}
