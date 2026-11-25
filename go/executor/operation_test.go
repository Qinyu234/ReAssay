package executor

import (
	"reassay/perm"
	"testing"
)

func TestPlanExternalBashIsIrreversible(t *testing.T) {
	__ractx := &_ra53bb8cdCtx{v0: t}
	defer func() {
		value := recover()
		_ra53bb8cdRecoverReturn(value)
	}()
	defer func() {
		_ra53bb8cdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra53bb8cdCtx struct {
	v0     *testing.T
	v1     perm.Capability
	v2     error
	v3     Call
	v4     *Executor
	v5     Operation
	v6     *Executor
	defers []func()
}

func (__ractx *_ra53bb8cdCtx) _ra53bb8cdStep1() {
	__ractx.v1, __ractx.v2 = localCapability("s1")
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdStep5() {
	__ractx.v0.Fatalf("create default capability: %v", __ractx.v2)
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdThen4() {
	__ractx._ra53bb8cdStep5()
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdIf2() {
	if __ractx._ra53bb8cdCond3() {
		__ractx._ra53bb8cdThen4()
	}
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdStep6() {
	__ractx.v3 = Call{ID: "call-ext", Name: "bash", Arguments: `{"command":"git push"}`}
	__ractx.v4 = &Executor{allowIrreversible: true}
	__ractx.v5, __ractx.v2 = __ractx.v4.plan(__ractx.v1, "s1", __ractx.v3)
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdCond8() bool {
	return __ractx.v2 != nil || __ractx.v5.Denied
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdStep10() {
	__ractx.v0.Fatalf("with AllowIrreversible true it should be allowed: op=%+v err=%v", __ractx.v5, __ractx.v2)
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdThen9() {
	__ractx._ra53bb8cdStep10()
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdIf7() {
	if __ractx._ra53bb8cdCond8() {
		__ractx._ra53bb8cdThen9()
	}
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdCond12() bool {
	return _raAny(func() bool {
		return __ractx.v5.Kind != "execute"
	}, func() bool {
		return !__ractx.v5.Writes
	}, func() bool {
		return __ractx.v5.Reversibility != "irreversible"
	})
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdStep14() {
	__ractx.v0.Fatalf("external command plan = %+v", __ractx.v5)
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdThen13() {
	__ractx._ra53bb8cdStep14()
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdIf11() {
	if __ractx._ra53bb8cdCond12() {
		__ractx._ra53bb8cdThen13()
	}
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdCond16() bool {
	return len(__ractx.v5.Residuals) == 0
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdStep18() {
	__ractx.v0.Fatalf("external command left no residual notes: %+v", __ractx.v5)
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdThen17() {
	__ractx._ra53bb8cdStep18()
}
