package world

import "testing"

func TestEffectTier2NeverPretends(t *testing.T) {
	__ractx := &_ra748abd13Ctx{v0: t}
	defer func() {
		value := recover()
		_ra748abd13RecoverReturn(value)
	}()
	defer func() {
		_ra748abd13RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra748abd13Ctx struct {
	v0     *testing.T
	v1     error
	v2     error
	v3     error
	v4     error
	v5     error
	defers []func()
}

func (__ractx *_ra748abd13Ctx) _ra748abd13Cond2() bool {
	return __ractx.v1 != nil
}
func (__ractx *_ra748abd13Ctx) _ra748abd13IfInit3() {
	_, __ractx.v1 = EffectPair(Effect{Tier: 2, Resource: "net",
		Identity: "curl https://example.test",
		Why:      "we can neither see nor compensate for changes made in the remote system"})
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Step5() {
	__ractx.v0.Fatalf("tier 2 should only pass when Why is provided: %v", __ractx.v1)
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Then4() {
	__ractx._ra748abd13Step5()
}
func (__ractx *_ra748abd13Ctx) _ra748abd13If1() {
	__ractx._ra748abd13IfInit3()
	if __ractx._ra748abd13Cond2() {
		__ractx._ra748abd13Then4()
	}
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Cond7() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra748abd13Ctx) _ra748abd13IfInit8() {
	_, __ractx.v2 = EffectPair(Effect{Tier: 2, Resource: "net",
		Identity: "curl x", Compensation: "run curl again", Why: "the remote is not observable"})
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Step10() {
	__ractx.v0.Fatal("tier 2 passed with a compensation action: that pretends comp" + "ensation is possible")
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Then9() {
	__ractx._ra748abd13Step10()
}
func (__ractx *_ra748abd13Ctx) _ra748abd13If6() {
	__ractx._ra748abd13IfInit8()
	if __ractx._ra748abd13Cond7() {
		__ractx._ra748abd13Then9()
	}
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Cond12() bool {
	return __ractx.v3 == nil
}
func (__ractx *_ra748abd13Ctx) _ra748abd13IfInit13() {
	_, __ractx.v3 = EffectPair(Effect{Tier: 2, Resource: "net", Identity: "curl x"})
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Step15() {
	__ractx.v0.Fatal("tier 2 passed without Why: if it cannot be compensated, say why")
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Then14() {
	__ractx._ra748abd13Step15()
}
func (__ractx *_ra748abd13Ctx) _ra748abd13If11() {
	__ractx._ra748abd13IfInit13()
	if __ractx._ra748abd13Cond12() {
		__ractx._ra748abd13Then14()
	}
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Cond17() bool {
	return __ractx.v4 == nil
}
