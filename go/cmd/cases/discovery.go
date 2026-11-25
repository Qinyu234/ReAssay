package main

import (
	"reassay/cases"
	"strings"
)

func loadAndValidate(root, only string) (result1 []cases.Plan, result2 error) {
	__ractx := &_raa008ff8aCtx{v0: root, v1: only}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_raa008ff8aRecoverReturn(value)
	}()
	defer func() {
		_raa008ff8aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa008ff8aCtx struct {
	v0     string
	v1     string
	t2     []cases.Plan
	t3     error
	v4     error
	v5     []string
	v6     error
	v7     []cases.Plan
	v8     string
	v9     cases.Plan
	v10    error
	defers []func()
	t12    []string
}

func (__ractx *_raa008ff8aCtx) _raa008ff8aCond2() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aIfInit3() {
	__ractx.v4 = validate(__ractx.v0)
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aThen4() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v4
		panic(_raa008ff8aReturn)
	}
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aIf1() {
	__ractx._raa008ff8aIfInit3()
	if __ractx._raa008ff8aCond2() {
		__ractx._raa008ff8aThen4()
	}
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aStep5() {
	__ractx.v5, __ractx.v6 = cases.Discover(__ractx.v0)
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aCond7() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aThen8() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v6
		panic(_raa008ff8aReturn)
	}
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aIf6() {
	if __ractx._raa008ff8aCond7() {
		__ractx._raa008ff8aThen8()
	}
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aStep9() {
	__ractx.v7 = make([]cases.Plan, 0, len(__ractx.v5))
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aRangeValue11() {
	__ractx.t12 = __ractx.v5
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aStep13() {
	__ractx.v9, __ractx.v10 = cases.Load(__ractx.v8)
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aCond15() bool {
	return __ractx.v10 != nil
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aThen16() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v10
		panic(_raa008ff8aReturn)
	}
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aIf14() {
	if __ractx._raa008ff8aCond15() {
		__ractx._raa008ff8aThen16()
	}
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aCond18() bool {
	return __ractx.v1 == "" || strings.HasPrefix(__ractx.v9.ID, __ractx.v1)
}
