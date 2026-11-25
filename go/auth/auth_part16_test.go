package auth

import (
	"reflect"
	"testing"
)

var _ra6db9cdc2Return = &struct{}{}

type _ra6db9cdc2Loop struct {
	id        int
	breakLoop bool
}

func _ra6db9cdc2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6db9cdc2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6db9cdc2Return {
		panic(value)
	}
}
func _ra6db9cdc2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6db9cdc2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6db9cdc2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6db9cdc2Loop)
	if !_ra6db9cdc2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6db9cdc2LoopMatches(signal _ra6db9cdc2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6db9cdc2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6db9cdc2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func checkRightsReflection(t *testing.T) {
	__ractx := &_ra8b45cc7cCtx{v0: t}
	defer func() {
		value := recover()
		_ra8b45cc7cRecoverReturn(value)
	}()
	defer func() {
		_ra8b45cc7cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8b45cc7cCtx struct {
	v0     *testing.T
	v1     reflect.Type
	v2     int
	v3     int
	defers []func()
}

func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cStep1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cStep2() {
	__ractx.v1 = reflect.TypeOf(Rights{})
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cCond4() bool {
	return __ractx.v2 != 6
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cIfInit5() {
	__ractx.v2 = __ractx.v1.NumMethod()
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cStep7() {
	__ractx.v0.Errorf("Rights should have 6 exported methods, got %d", __ractx.v2)
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cThen6() {
	__ractx._ra8b45cc7cStep7()
}
