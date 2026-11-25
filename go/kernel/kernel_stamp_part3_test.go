package kernel

import (
	"reassay/world"
	"testing"
)

func TestNodeIDIsStable(t *testing.T) {
	__ractx := &_ra336a92aaCtx{v0: t}
	defer func() {
		value := recover()
		_ra336a92aaRecoverReturn(value)
	}()
	defer func() {
		_ra336a92aaRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra336a92aaCtx struct {
	v0     *testing.T
	v1     string
	v2     *K
	v3     error
	v4     *K
	v5     error
	v6     []world.Record
	v7     func(stamp string) string
	v8     string
	v9     string
	defers []func()
}

func (__ractx *_ra336a92aaCtx) _ra336a92aaStep1() {
	__ractx.v1 = __ractx.v0.TempDir()
	__ractx.v2, __ractx.v3 = Open(__ractx.v1)
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaThen4() {
	__ractx._ra336a92aaStep5()
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaIf2() {
	if __ractx._ra336a92aaCond3() {
		__ractx._ra336a92aaThen4()
	}
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaStep6() {
	__ractx.v4, __ractx.v3 = Open(__ractx.v1)
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaStep10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaThen9() {
	__ractx._ra336a92aaStep10()
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaIf7() {
	if __ractx._ra336a92aaCond8() {
		__ractx._ra336a92aaThen9()
	}
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaCond12() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaIfInit13() {
	_, __ractx.v5 = __ractx.v2.Apply(Meta{Actor: ActorHuman},
		[]world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("x")}})
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaStep15() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaThen14() {
	__ractx._ra336a92aaStep15()
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaIf11() {
	__ractx._ra336a92aaIfInit13()
	if __ractx._ra336a92aaCond12() {
		__ractx._ra336a92aaThen14()
	}
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaStep16() {
	__ractx.v6, __ractx.v3 = __ractx.v4.Chain().Records()
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaCond18() bool {
	return __ractx.v3 != nil
}
