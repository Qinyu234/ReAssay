package bash

import "testing"

func (__ractx *_ra5a862123Ctx) _ra5a862123Range13() {
	__ractx._ra5a862123RangeValue14()
	for __ractx.v7 = range __ractx.t10 {
		if _ra5a862123RunLoop(2, func() {
			__ractx._ra5a862123Loop15()
		}) {
			return
		}
	}
}
func (__ractx *_ra5a862123Ctx) execute() {
	__ractx._ra5a862123Step1()
	__ractx._ra5a862123Step2()
	__ractx._ra5a862123Step3()
	__ractx._ra5a862123Range4()
	__ractx._ra5a862123Step8()
	__ractx._ra5a862123If9()
	__ractx._ra5a862123Range13()
}

var _ra5a862123Return = &struct{}{}

type _ra5a862123Loop struct {
	id        int
	breakLoop bool
}

func _ra5a862123RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5a862123RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5a862123Return {
		panic(value)
	}
}
func _ra5a862123RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5a862123RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5a862123RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5a862123Loop)
	if !_ra5a862123LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5a862123LoopMatches(signal _ra5a862123Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5a862123All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5a862123Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestEffectProgramsAreObservable(t *testing.T) {
	for program := range effectPrograms {
		if _, ok := effectKind(program); !ok {
			t.Errorf("%s is in effectPrograms but effectKind does not know it: eff"+"ects would be silently missed", program)
		}
	}
}
func TestRefusedPrograms(t *testing.T) {
	__ractx := &_rac9e7dcf1Ctx{v0: t}
	defer func() {
		value := recover()
		_rac9e7dcf1RecoverReturn(value)
	}()
	defer func() {
		_rac9e7dcf1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
