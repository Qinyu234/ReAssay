package world

import "errors"

func (__ractx *_rad4de0eafCtx) _rad4de0eafFor7() {
	__ractx._rad4de0eafInit8()
	for __ractx._rad4de0eafCond9() {
		if _rad4de0eafRunLoop(1, func() {
			__ractx._rad4de0eafLoop10()
		}) {
			return
		}
		__ractx._rad4de0eafPost15()
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafCase17() bool {
	return __ractx.t11 == 0
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafCaseBody18() {
	{
		__ractx.t4, __ractx.t5 = 0, errors.New("these bytes are no longer in the file")
		panic(_rad4de0eafReturn)
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafCase19() bool {
	return __ractx.t11 == 1
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafCaseBody20() {
	{
		__ractx.t4, __ractx.t5 = __ractx.v6[0], nil
		panic(_rad4de0eafReturn)
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafRangeValue23() {
	__ractx.t12 = __ractx.v6
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafCond26() bool {
	return uint64(__ractx.v8) == __ractx.v3
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafThen27() {
	{
		__ractx.t4, __ractx.t5 = __ractx.v8, nil
		panic(_rad4de0eafReturn)
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafIf25() {
	if __ractx._rad4de0eafCond26() {
		__ractx._rad4de0eafThen27()
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafLoop24() {
	__ractx._rad4de0eafIf25()
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafRange22() {
	__ractx._rad4de0eafRangeValue23()
	for _, __ractx.v8 = range __ractx.t12 {
		if _rad4de0eafRunLoop(2, func() {
			__ractx._rad4de0eafLoop24()
		}) {
			return
		}
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafRangeValue29() {
	__ractx.t13 = __ractx.v6
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafCond32() bool {
	return uint64(__ractx.v9) == __ractx.v2
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafThen33() {
	{
		__ractx.t4, __ractx.t5 = __ractx.v9, nil
		panic(_rad4de0eafReturn)
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafIf31() {
	if __ractx._rad4de0eafCond32() {
		__ractx._rad4de0eafThen33()
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafLoop30() {
	__ractx._rad4de0eafIf31()
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafRange28() {
	__ractx._rad4de0eafRangeValue29()
	for _, __ractx.v9 = range __ractx.t13 {
		if _rad4de0eafRunLoop(3, func() {
			__ractx._rad4de0eafLoop30()
		}) {
			return
		}
	}
}
