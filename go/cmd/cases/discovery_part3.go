package main

import "reassay/cases"

func _raa008ff8aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa008ff8aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func validate(root string) (result1 error) {
	__ractx := &_raeace119bCtx{v0: root}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raeace119bRecoverReturn(value)
	}()
	defer func() {
		_raeace119bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raeace119bCtx struct {
	v0     string
	t1     error
	v2     []string
	v3     error
	v4     error
	v5     string
	v6     cases.Plan
	v7     error
	v8     error
	defers []func()
	t10    []string
}

func (__ractx *_raeace119bCtx) _raeace119bStep1() {
	__ractx.v2, __ractx.v3 = cases.Discover(__ractx.v0)
}
func (__ractx *_raeace119bCtx) _raeace119bCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raeace119bCtx) _raeace119bThen4() {
	{
		__ractx.t1 = __ractx.v3
		panic(_raeace119bReturn)
	}
}
func (__ractx *_raeace119bCtx) _raeace119bIf2() {
	if __ractx._raeace119bCond3() {
		__ractx._raeace119bThen4()
	}
}
func (__ractx *_raeace119bCtx) _raeace119bCond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raeace119bCtx) _raeace119bIfInit7() {
	__ractx.v4 = cases.CheckSources(__ractx.v0)
}
func (__ractx *_raeace119bCtx) _raeace119bThen8() {
	{
		__ractx.t1 = __ractx.v4
		panic(_raeace119bReturn)
	}
}
func (__ractx *_raeace119bCtx) _raeace119bIf5() {
	__ractx._raeace119bIfInit7()
	if __ractx._raeace119bCond6() {
		__ractx._raeace119bThen8()
	}
}
func (__ractx *_raeace119bCtx) _raeace119bRangeValue10() {
	__ractx.t10 = __ractx.v2
}
func (__ractx *_raeace119bCtx) _raeace119bStep12() {
	__ractx.v6, __ractx.v7 = cases.Load(__ractx.v5)
}
func (__ractx *_raeace119bCtx) _raeace119bCond14() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raeace119bCtx) _raeace119bThen15() {
	{
		__ractx.t1 = __ractx.v7
		panic(_raeace119bReturn)
	}
}
