package executor

import (
	"reassay/perm"
	"testing"
)

func (__ractx *_ra9eda1931Ctx) _ra9eda1931If12() {
	if __ractx._ra9eda1931Cond13() {
		__ractx._ra9eda1931Then14()
	}
}
func (__ractx *_ra9eda1931Ctx) execute() {
	__ractx._ra9eda1931Step1()
	__ractx._ra9eda1931If2()
	__ractx._ra9eda1931Step6()
	__ractx._ra9eda1931Step7()
	__ractx._ra9eda1931If8()
	__ractx._ra9eda1931If12()
}

var _ra9eda1931Return = &struct{}{}

type _ra9eda1931Loop struct {
	id        int
	breakLoop bool
}

func _ra9eda1931RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9eda1931RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9eda1931Return {
		panic(value)
	}
}
func _ra9eda1931RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9eda1931RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9eda1931RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9eda1931Loop)
	if !_ra9eda1931LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9eda1931LoopMatches(signal _ra9eda1931Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9eda1931All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9eda1931Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPlanEditIsReversibleSplice(t *testing.T) {
	__ractx := &_ra89898d91Ctx{v0: t}
	defer func() {
		value := recover()
		_ra89898d91RecoverReturn(value)
	}()
	defer func() {
		_ra89898d91RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra89898d91Ctx struct {
	v0     *testing.T
	v1     perm.Capability
	v2     error
	v3     Operation
	defers []func()
}

func (__ractx *_ra89898d91Ctx) _ra89898d91Step1() {
	__ractx.v1, __ractx.v2 = localCapability("s1")
}
func (__ractx *_ra89898d91Ctx) _ra89898d91Cond3() bool {
	return __ractx.v2 != nil
}
