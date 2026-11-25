package executor

import (
	"reassay/perm"
	"strings"
	"testing"
)

func _ra53bb8cdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra53bb8cdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPlanRejectsUnparsableBash(t *testing.T) {
	__ractx := &_ra9eda1931Ctx{v0: t}
	defer func() {
		value := recover()
		_ra9eda1931RecoverReturn(value)
	}()
	defer func() {
		_ra9eda1931RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9eda1931Ctx struct {
	v0     *testing.T
	v1     perm.Capability
	v2     error
	v3     *Executor
	v4     Operation
	defers []func()
}

func (__ractx *_ra9eda1931Ctx) _ra9eda1931Step1() {
	__ractx.v1, __ractx.v2 = localCapability("s1")
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931Step5() {
	__ractx.v0.Fatalf("create default capability: %v", __ractx.v2)
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931Then4() {
	__ractx._ra9eda1931Step5()
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931If2() {
	if __ractx._ra9eda1931Cond3() {
		__ractx._ra9eda1931Then4()
	}
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931Step6() {
	__ractx.v3 = &Executor{}
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931Step7() {
	__ractx.v4, __ractx.v2 = __ractx.v3.plan(__ractx.v1, "s1",
		Call{ID: "call-bad", Name: "bash", Arguments: `{"command":"|"}`})
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931Cond9() bool {
	return __ractx.v2 == nil || !__ractx.v4.Denied
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931Step11() {
	__ractx.v0.Fatalf("an unparsable command was not denied: op=%+v err=%v", __ractx.v4, __ractx.v2)
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931Then10() {
	__ractx._ra9eda1931Step11()
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931If8() {
	if __ractx._ra9eda1931Cond9() {
		__ractx._ra9eda1931Then10()
	}
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931Cond13() bool {
	return !strings.Contains(__ractx.v4.Reason, "bash parse failed")
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931Step15() {
	__ractx.v0.Fatalf("denial reason = %q", __ractx.v4.Reason)
}
func (__ractx *_ra9eda1931Ctx) _ra9eda1931Then14() {
	__ractx._ra9eda1931Step15()
}
