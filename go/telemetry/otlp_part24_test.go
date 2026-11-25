package telemetry

import (
	"testing"
)

func (__ractx *_raa29253c4Ctx) _raa29253c4Step6() {
	__ractx.v0.Run(__ractx.v3.name,
		func(t *testing.T) { (&reassayLit2a56fc02Capture{v0: __ractx, v1: t}).reassayLit2a56fc02(t) })
}
func (__ractx *_raa29253c4Ctx) _raa29253c4Loop5() {
	__ractx._raa29253c4Step6()
}
func (__ractx *_raa29253c4Ctx) _raa29253c4Range3() {
	__ractx._raa29253c4RangeValue4()
	for _, __ractx.v3 = range __ractx.t5 {
		if _raa29253c4RunLoop(1, func() {
			__ractx._raa29253c4Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_raa29253c4Ctx) execute() {
	__ractx._raa29253c4Step1()
	__ractx._raa29253c4Step2()
	__ractx._raa29253c4Range3()
}

var _raa29253c4Return = &struct{}{}

type _raa29253c4Loop struct {
	id        int
	breakLoop bool
}

func _raa29253c4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa29253c4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa29253c4Return {
		panic(value)
	}
}
func _raa29253c4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa29253c4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa29253c4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa29253c4Loop)
	if !_raa29253c4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa29253c4LoopMatches(signal _raa29253c4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa29253c4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa29253c4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
