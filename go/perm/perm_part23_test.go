package perm

import "testing"

func _rabf50c199RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabf50c199Return {
		panic(value)
	}
}
func _rabf50c199RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabf50c199RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabf50c199RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabf50c199Loop)
	if !_rabf50c199LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabf50c199LoopMatches(signal _rabf50c199Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabf50c199All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabf50c199Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestNarrowKeepsPathAndAuthRights(t *testing.T) {
	__ractx := &_raed50e717Ctx{v0: t}
	defer func() {
		value := recover()
		_raed50e717RecoverReturn(value)
	}()
	defer func() {
		_raed50e717RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raed50e717Ctx struct {
	v0     *testing.T
	v1     Capability
	v2     Capability
	v3     error
	v4     error
	v5     error
	v6     error
	v7     error
	v8     error
	v9     error
	v10    Kind
	defers []func()
	t12    map[Kind]bool
}

func (__ractx *_raed50e717Ctx) _raed50e717Step1() {
	__ractx.v1 = mustGrant(__ractx.v0, testOptions())
}
func (__ractx *_raed50e717Ctx) _raed50e717Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Narrow("sess-child", false)
}
func (__ractx *_raed50e717Ctx) _raed50e717Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raed50e717Ctx) _raed50e717Step6() {
	__ractx.v0.Fatalf("Narrow: %v", __ractx.v3)
}
func (__ractx *_raed50e717Ctx) _raed50e717Then5() {
	__ractx._raed50e717Step6()
}
func (__ractx *_raed50e717Ctx) _raed50e717If3() {
	if __ractx._raed50e717Cond4() {
		__ractx._raed50e717Then5()
	}
}
func (__ractx *_raed50e717Ctx) _raed50e717Cond8() bool {
	return __ractx.v4 != nil
}
