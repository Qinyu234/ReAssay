package configuration_test

import (
	"path/filepath"
	"reassay/configuration"
	"testing"
)

func _ra348818c8LoopMatches(signal _ra348818c8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra348818c8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra348818c8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPersonaComponentPublishAndReadBack(t *testing.T) {
	__ractx := &_ra951152feCtx{v0: t}
	defer func() {
		value := recover()
		_ra951152feRecoverReturn(value)
	}()
	defer func() {
		_ra951152feRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra951152feCtx struct {
	v0     *testing.T
	v1     string
	v2     *configuration.Store
	v3     configuration.Revision
	v4     configuration.Configuration
	v5     configuration.Revision
	v6     error
	v7     configuration.Component
	v8     configuration.Revision
	v9     configuration.Configuration
	v10    configuration.Revision
	v11    configuration.Component
	v12    error
	v13    *configuration.Store
	v14    configuration.Revision
	v15    configuration.Revision
	defers []func()
}

func (__ractx *_ra951152feCtx) _ra951152feStep1() {
	__ractx.v1 = filepath.Join(__ractx.v0.TempDir(), "configurations.json")
}
func (__ractx *_ra951152feCtx) _ra951152feStep2() {
	__ractx.v2 = openStore(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra951152feCtx) _ra951152feStep3() {
	__ractx.v3 = fullRevision()
}
func (__ractx *_ra951152feCtx) _ra951152feStep4() {
	__ractx.v3.Components = append(__ractx.v3.Components,
		configuration.Component{Kind: "persona", ID: "persona_architect", Version: "7"})
}
func (__ractx *_ra951152feCtx) _ra951152feStep5() {
	__ractx.v4, __ractx.v5, __ractx.v6 = __ractx.v2.Create("Persona", __ractx.v3)
}
func (__ractx *_ra951152feCtx) _ra951152feCond7() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra951152feCtx) _ra951152feStep9() {
	__ractx.v0.Fatalf("Create with persona component: %v", __ractx.v6)
}
func (__ractx *_ra951152feCtx) _ra951152feThen8() {
	__ractx._ra951152feStep9()
}
func (__ractx *_ra951152feCtx) _ra951152feIf6() {
	if __ractx._ra951152feCond7() {
		__ractx._ra951152feThen8()
	}
}
