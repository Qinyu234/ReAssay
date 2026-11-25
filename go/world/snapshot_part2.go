package world

func (__ractx *_ra65da0dfaCtx) _ra65da0dfaLoop14() {
	__ractx._ra65da0dfaStep15()
	__ractx._ra65da0dfaStep16()
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaPost17() {
	__ractx.v12++
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaFor11() {
	__ractx._ra65da0dfaInit12()
	for __ractx._ra65da0dfaCond13() {
		if _ra65da0dfaRunLoop(1, func() {
			__ractx._ra65da0dfaLoop14()
		}) {
			return
		}
		__ractx._ra65da0dfaPost17()
	}
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaStep18() {
	go feedCaptureJobs(__ractx.v7, __ractx.v3, __ractx.v9)
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaStep19() {
	go func() {
		__ractx.v11.Wait()
		close(__ractx.v10)
	}()
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaRangeValue21() {
	__ractx.t16 = __ractx.v10
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaCond24() bool {
	return __ractx.v14.err != nil
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaCond27() bool {
	return __ractx.v13 == nil
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaStep29() {
	__ractx.v13 = __ractx.v14.err
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaStep30() {
	__ractx.v8()
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaThen28() {
	__ractx._ra65da0dfaStep29()
	__ractx._ra65da0dfaStep30()
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaIf26() {
	if __ractx._ra65da0dfaCond27() {
		__ractx._ra65da0dfaThen28()
	}
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaThen25() {
	__ractx._ra65da0dfaIf26()
	panic(_ra65da0dfaLoop{id: 2, breakLoop: false})
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaIf23() {
	if __ractx._ra65da0dfaCond24() {
		__ractx._ra65da0dfaThen25()
	}
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaStep31() {
	__ractx.v5.Files[__ractx.v14.path] = __ractx.v14.digest
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaLoop22() {
	__ractx._ra65da0dfaIf23()
	__ractx._ra65da0dfaStep31()
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaRange20() {
	__ractx._ra65da0dfaRangeValue21()
	for __ractx.v14 = range __ractx.t16 {
		if _ra65da0dfaRunLoop(2, func() {
			__ractx._ra65da0dfaLoop22()
		}) {
			return
		}
	}
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaCond33() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaThen34() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v13
		panic(_ra65da0dfaReturn)
	}
}
