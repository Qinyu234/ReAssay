package configuration_test

import (
	"path/filepath"
	"reassay/configuration"
	"testing"
)

func (__ractx *_ra741e9bddCtx) execute() {
	__ractx._ra741e9bddStep1()
	__ractx._ra741e9bddStep2()
	__ractx._ra741e9bddStep3()
	__ractx._ra741e9bddRange4()
	__ractx._ra741e9bddStep18()
	__ractx._ra741e9bddIf19()
	__ractx._ra741e9bddIf23()
	__ractx._ra741e9bddStep28()
	__ractx._ra741e9bddIf29()
	__ractx._ra741e9bddIf33()
}

var _ra741e9bddReturn = &struct{}{}

type _ra741e9bddLoop struct {
	id        int
	breakLoop bool
}

func _ra741e9bddRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra741e9bddRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra741e9bddReturn {
		panic(value)
	}
}
func _ra741e9bddRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra741e9bddRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra741e9bddRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra741e9bddLoop)
	if !_ra741e9bddLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra741e9bddLoopMatches(signal _ra741e9bddLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra741e9bddAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra741e9bddAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPublishValidatesAndKeepsLatestOnFailure(t *testing.T) {
	__ractx := &_raeaca8f48Ctx{v0: t}
	defer func() {
		value := recover()
		_raeaca8f48RecoverReturn(value)
	}()
	defer func() {
		_raeaca8f48RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raeaca8f48Ctx struct {
	v0     *testing.T
	v1     *configuration.Store
	v2     configuration.Configuration
	v3     error
	v4     error
	v5     configuration.Revision
	v6     error
	v7     configuration.Configuration
	v8     configuration.Revision
	defers []func()
}

func (__ractx *_raeaca8f48Ctx) _raeaca8f48Step1() {
	__ractx.v1 = openStore(__ractx.v0, filepath.Join(__ractx.v0.TempDir(), "configurations.json"))
}
