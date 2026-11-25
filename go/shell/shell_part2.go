package shell

import "fmt"

func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIf10() {
	if __ractx._raa7c01d5aCond11() {
		__ractx._raa7c01d5aThen12()
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aCond14() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIfInit15() {
	__ractx.v7 = launch(__ractx.v0, __ractx.v4, __ractx.v5)
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aThen16() {
	{
		__ractx.v2, __ractx.v3 = __ractx.v2, fmt.Errorf("shell: failed to open with %s: %w", __ractx.v4, __ractx.v7)
		panic(_raa7c01d5aReturn)
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIf13() {
	__ractx._raa7c01d5aIfInit15()
	if __ractx._raa7c01d5aCond14() {
		__ractx._raa7c01d5aThen16()
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aThen7() {
	__ractx._raa7c01d5aStep8()
	__ractx._raa7c01d5aStep9()
	__ractx._raa7c01d5aIf10()
	__ractx._raa7c01d5aIf13()
	{
		__ractx.v2, __ractx.v3 = __ractx.v2, nil
		panic(_raa7c01d5aReturn)
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIf4() {
	__ractx._raa7c01d5aIfInit6()
	if __ractx._raa7c01d5aCond5() {
		__ractx._raa7c01d5aThen7()
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aRangeValue18() {
	__ractx.t20 = browserCandidates()
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aStep20() {
	__ractx.v10, __ractx.v11 = appArgs(__ractx.v1)
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aCond22() bool {
	return __ractx.v11 != nil
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aThen23() {
	{
		__ractx.v2, __ractx.v3 = "", __ractx.v11
		panic(_raa7c01d5aReturn)
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIf21() {
	if __ractx._raa7c01d5aCond22() {
		__ractx._raa7c01d5aThen23()
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aCond25() bool {
	return __ractx.v12 != nil
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIfInit26() {
	__ractx.v12 = launch(__ractx.v0, __ractx.v9.name, __ractx.v10)
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aStep28() {
	__ractx.v8 = append(__ractx.v8, __ractx.v9.label+": "+__ractx.v12.Error())
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aThen27() {
	__ractx._raa7c01d5aStep28()
	panic(_raa7c01d5aLoop{id: 1, breakLoop: false})
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIf24() {
	__ractx._raa7c01d5aIfInit26()
	if __ractx._raa7c01d5aCond25() {
		__ractx._raa7c01d5aThen27()
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aLoop19() {
	__ractx._raa7c01d5aStep20()
	__ractx._raa7c01d5aIf21()
	__ractx._raa7c01d5aIf24()
	{
		__ractx.v2, __ractx.v3 = __ractx.v9.label+" --app", nil
		panic(_raa7c01d5aReturn)
	}
}
