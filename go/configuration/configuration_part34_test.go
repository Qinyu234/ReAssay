package configuration_test

import (
	"path/filepath"
	"reassay/configuration"
	"testing"
)

func _ra890d4149RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra890d4149Return {
		panic(value)
	}
}
func _ra890d4149RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra890d4149RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra890d4149RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra890d4149Loop)
	if !_ra890d4149LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra890d4149LoopMatches(signal _ra890d4149Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra890d4149All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra890d4149Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestReloadEmptyOrMissingFileYieldsEmptyList(t *testing.T) {
	__ractx := &_ra9dc4ba1aCtx{v0: t}
	defer func() {
		value := recover()
		_ra9dc4ba1aRecoverReturn(value)
	}()
	defer func() {
		_ra9dc4ba1aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9dc4ba1aCtx struct {
	v0     *testing.T
	v1     string
	v2     *configuration.Store
	v3     error
	v4     error
	v5     error
	v6     []configuration.Configuration
	v7     error
	v8     error
	v9     error
	defers []func()
}

func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep1() {
	__ractx.v1 = filepath.Join(__ractx.v0.TempDir(), "configurations.json")
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep2() {
	__ractx.v2 = openStore(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIfInit5() {
	_, _, __ractx.v3 = __ractx.v2.Create("Draft", fullRevision())
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep7() {
	__ractx.v0.Fatalf("Create: %v", __ractx.v3)
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aThen6() {
	__ractx._ra9dc4ba1aStep7()
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIf3() {
	__ractx._ra9dc4ba1aIfInit5()
	if __ractx._ra9dc4ba1aCond4() {
		__ractx._ra9dc4ba1aThen6()
	}
}
