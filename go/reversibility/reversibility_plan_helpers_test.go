package reversibility

import "testing"

func assertReversiblePlan(t *testing.T, plan Plan) {
	__ractx := &_rac0b1b6c4Ctx{v0: t, v1: plan}
	defer func() {
		value := recover()
		_rac0b1b6c4RecoverReturn(value)
	}()
	defer func() {
		_rac0b1b6c4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac0b1b6c4Ctx struct {
	v0     *testing.T
	v1     Plan
	defers []func()
}

func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Cond3() bool {
	return __ractx.v1.Class != Reversible
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Step5() {
	__ractx.v0.Fatalf("purely reversible plan class = %s, want reversible", __ractx.v1.Class)
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Then4() {
	__ractx._rac0b1b6c4Step5()
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4If2() {
	if __ractx._rac0b1b6c4Cond3() {
		__ractx._rac0b1b6c4Then4()
	}
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Cond7() bool {
	return __ractx.v1.NeedsCheckpoint
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Step9() {
	__ractx.v0.Fatal("a purely reversible plan should not require a checkpoint")
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Then8() {
	__ractx._rac0b1b6c4Step9()
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4If6() {
	if __ractx._rac0b1b6c4Cond7() {
		__ractx._rac0b1b6c4Then8()
	}
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Cond11() bool {
	return len(__ractx.v1.Residuals) != 0
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Step13() {
	__ractx.v0.Fatalf("purely reversible plan residual count = %d, want 0", len(__ractx.v1.Residuals))
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Then12() {
	__ractx._rac0b1b6c4Step13()
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4If10() {
	if __ractx._rac0b1b6c4Cond11() {
		__ractx._rac0b1b6c4Then12()
	}
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Cond15() bool {
	return __ractx.v1.Reason != ""
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Step17() {
	__ractx.v0.Fatalf("purely reversible plan reason = %q, want empty", __ractx.v1.Reason)
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4Then16() {
	__ractx._rac0b1b6c4Step17()
}
func (__ractx *_rac0b1b6c4Ctx) _rac0b1b6c4If14() {
	if __ractx._rac0b1b6c4Cond15() {
		__ractx._rac0b1b6c4Then16()
	}
}
func (__ractx *_rac0b1b6c4Ctx) execute() {
	__ractx._rac0b1b6c4Step1()
	__ractx._rac0b1b6c4If2()
	__ractx._rac0b1b6c4If6()
	__ractx._rac0b1b6c4If10()
	__ractx._rac0b1b6c4If14()
}
