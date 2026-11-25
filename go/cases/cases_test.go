package cases

import "testing"

func TestFixtureSuite(t *testing.T) {
	__ractx := &_ra5ba70c2Ctx{v0: t}
	defer func() {
		value := recover()
		_ra5ba70c2RecoverReturn(value)
	}()
	defer func() {
		_ra5ba70c2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra5ba70c2Ctx struct {
	v0     *testing.T
	v1     []Plan
	v2     error
	v3     error
	v4     error
	v5     map[string]string
	v6     Plan
	v7     string
	v8     error
	v9     int
	v10    error
	defers []func()
	t12    []Plan
}

func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Step1() {
	__ractx.v1, __ractx.v2 = ValidateSuite(FixtureDir)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Then4() {
	__ractx._ra5ba70c2Step5()
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2If2() {
	if __ractx._ra5ba70c2Cond3() {
		__ractx._ra5ba70c2Then4()
	}
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Cond7() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2IfInit8() {
	__ractx.v3 = CheckSources(FixtureDir)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Step10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Then9() {
	__ractx._ra5ba70c2Step10()
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2If6() {
	__ractx._ra5ba70c2IfInit8()
	if __ractx._ra5ba70c2Cond7() {
		__ractx._ra5ba70c2Then9()
	}
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Cond12() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2IfInit13() {
	__ractx.v4 = ensureNoGoComments(FixtureDir)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Step15() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Then14() {
	__ractx._ra5ba70c2Step15()
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2If11() {
	__ractx._ra5ba70c2IfInit13()
	if __ractx._ra5ba70c2Cond12() {
		__ractx._ra5ba70c2Then14()
	}
}
