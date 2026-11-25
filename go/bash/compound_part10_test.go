package bash

import (
	"strings"
	"testing"
)

func _ra85292f6fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra85292f6fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra85292f6fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra85292f6fLoop)
	if !_ra85292f6fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra85292f6fLoopMatches(signal _ra85292f6fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra85292f6fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra85292f6fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestBackgroundIsStillDenied(t *testing.T) {
	__ractx := &_ra7153d070Ctx{v0: t}
	defer func() {
		value := recover()
		_ra7153d070RecoverReturn(value)
	}()
	defer func() {
		_ra7153d070RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7153d070Ctx struct {
	v0     *testing.T
	v1     string
	v2     error
	defers []func()
	t4     []string
}

func (__ractx *_ra7153d070Ctx) _ra7153d070RangeValue2() {
	__ractx.t4 = []string{"a & b", "echo a&b", "echo a &"}
}
func (__ractx *_ra7153d070Ctx) _ra7153d070Step4() {
	_, __ractx.v2 = ParseScript(__ractx.v1)
}
func (__ractx *_ra7153d070Ctx) _ra7153d070Cond6() bool {
	return __ractx.v2 == nil || !strings.Contains(__ractx.v2.Error(), "background")
}
func (__ractx *_ra7153d070Ctx) _ra7153d070Step8() {
	__ractx.v0.Errorf("%q error = %v", __ractx.v1, __ractx.v2)
}
func (__ractx *_ra7153d070Ctx) _ra7153d070Then7() {
	__ractx._ra7153d070Step8()
}
func (__ractx *_ra7153d070Ctx) _ra7153d070If5() {
	if __ractx._ra7153d070Cond6() {
		__ractx._ra7153d070Then7()
	}
}
func (__ractx *_ra7153d070Ctx) _ra7153d070Loop3() {
	__ractx._ra7153d070Step4()
	__ractx._ra7153d070If5()
}
func (__ractx *_ra7153d070Ctx) _ra7153d070Range1() {
	__ractx._ra7153d070RangeValue2()
	for _, __ractx.v1 = range __ractx.t4 {
		if _ra7153d070RunLoop(1, func() {
			__ractx._ra7153d070Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra7153d070Ctx) execute() {
	__ractx._ra7153d070Range1()
}
