package configuration_test

import (
	"errors"
	"path/filepath"
	"reassay/configuration"
	"testing"
)

type _ra741e9bddCtx struct {
	v0     *testing.T
	v1     *configuration.Store
	v2     configuration.Revision
	v3     string
	v4     configuration.Revision
	v5     error
	v6     *configuration.ValidationError
	v7     configuration.Configuration
	v8     configuration.Revision
	v9     error
	v10    error
	v11    configuration.Configuration
	v12    configuration.Revision
	defers []func()
	t14    []string
}

func (__ractx *_ra741e9bddCtx) _ra741e9bddStep1() {
	__ractx.v1 = openStore(__ractx.v0, filepath.Join(__ractx.v0.TempDir(), "configurations.json"))
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep2() {
	__ractx.v2 = fullRevision()
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep3() {
	__ractx.v2.Components = []configuration.Component{{Kind: "plugin", ID: "plugin_a", Version: "1"}}
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddRangeValue5() {
	__ractx.t14 = []string{"agent", "prompt", "PERSONA", ""}
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep7() {
	__ractx.v4 = fullRevision()
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep8() {
	__ractx.v4.Components = []configuration.Component{{Kind: __ractx.v3, ID: "component_a", Version: "1"}}
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep9() {
	_, _, __ractx.v5 = __ractx.v1.Create("Unknown kind", __ractx.v4)
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddCond11() bool {
	return !errors.Is(__ractx.v5, configuration.ErrInvalid)
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep13() {
	__ractx.v0.Fatalf("Create kind %q error = %v, want ErrInvalid", __ractx.v3, __ractx.v5)
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddThen12() {
	__ractx._ra741e9bddStep13()
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddIf10() {
	if __ractx._ra741e9bddCond11() {
		__ractx._ra741e9bddThen12()
	}
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddCond15() bool {
	return !errors.As(__ractx.v5, &__ractx.v6) || __ractx.v6.Field != "components[0].kind"
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep17() {
	__ractx.v0.Fatalf("Create kind %q error = %v, want components[0].kind", __ractx.v3, __ractx.v5)
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddThen16() {
	__ractx._ra741e9bddStep17()
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddIf14() {
	if __ractx._ra741e9bddCond15() {
		__ractx._ra741e9bddThen16()
	}
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddLoop6() {
	__ractx._ra741e9bddStep7()
	__ractx._ra741e9bddStep8()
	__ractx._ra741e9bddStep9()
	__ractx._ra741e9bddIf10()
	{
		__ractx.v6 = *new(*configuration.ValidationError)
	}
	__ractx._ra741e9bddIf14()
}
