package cases

import (
	"context"
	"os/exec"
)

func selectVariant(ctx context.Context, plan Plan) (result1 Variant, result2 string) {
	__ractx := &_raa0e96fe2Ctx{v0: ctx, v1: plan}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_raa0e96fe2RecoverReturn(value)
	}()
	defer func() {
		_raa0e96fe2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa0e96fe2Ctx struct {
	v0     context.Context
	v1     Plan
	t2     Variant
	t3     string
	v4     []string
	v5     Variant
	v6     bool
	v7     Command
	v8     error
	v9     string
	defers []func()
	t11    []Variant
	t12    []Command
}

func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2RangeValue2() {
	__ractx.t11 = __ractx.v1.variants()
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Cond5() bool {
	return !probeAvailable(__ractx.v0, __ractx.v5)
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Step7() {
	__ractx.v4 = append(__ractx.v4, __ractx.v5.Name+": capability probe failed")
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Then6() {
	__ractx._raa0e96fe2Step7()
	panic(_raa0e96fe2Loop{id: 1, breakLoop: false})
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2If4() {
	if __ractx._raa0e96fe2Cond5() {
		__ractx._raa0e96fe2Then6()
	}
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Step8() {
	__ractx.v6 = true
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2RangeValue10() {
	__ractx.t12 = __ractx.v5.Commands
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Cond13() bool {
	return __ractx.v7.Optional
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Then14() {
	panic(_raa0e96fe2Loop{id: 2, breakLoop: false})
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2If12() {
	if __ractx._raa0e96fe2Cond13() {
		__ractx._raa0e96fe2Then14()
	}
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Cond16() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2IfInit17() {
	_, __ractx.v8 = exec.LookPath(__ractx.v7.Argv[0])
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Step19() {
	__ractx.v6 = false
	__ractx.v4 = append(__ractx.v4, __ractx.v5.Name+": "+__ractx.v7.Argv[0]+" is unavailable")
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Then18() {
	__ractx._raa0e96fe2Step19()
	panic(_raa0e96fe2Loop{id: 2, breakLoop: true})
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2If15() {
	__ractx._raa0e96fe2IfInit17()
	if __ractx._raa0e96fe2Cond16() {
		__ractx._raa0e96fe2Then18()
	}
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Loop11() {
	__ractx._raa0e96fe2If12()
	__ractx._raa0e96fe2If15()
}
