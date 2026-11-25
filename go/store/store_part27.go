package store

func (__ractx *_raf34a452cCtx) _raf34a452cThen20() {
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v7
		panic(_raf34a452cReturn)
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cIf18() {
	if __ractx._raf34a452cCond19() {
		__ractx._raf34a452cThen20()
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cCond22() bool {
	return __ractx.v6.Next()
}
func (__ractx *_raf34a452cCtx) _raf34a452cStep24() {
	__ractx.v9, __ractx.v10 = scanSession(__ractx.v0, __ractx.v6)
}
func (__ractx *_raf34a452cCtx) _raf34a452cCond26() bool {
	return __ractx.v10 != nil
}
func (__ractx *_raf34a452cCtx) _raf34a452cThen27() {
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v10
		panic(_raf34a452cReturn)
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cIf25() {
	if __ractx._raf34a452cCond26() {
		__ractx._raf34a452cThen27()
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cStep28() {
	__ractx.v8 = append(__ractx.v8, __ractx.v9)
}
func (__ractx *_raf34a452cCtx) _raf34a452cLoop23() {
	__ractx._raf34a452cStep24()
	__ractx._raf34a452cIf25()
	__ractx._raf34a452cStep28()
}
func (__ractx *_raf34a452cCtx) _raf34a452cFor21() {
	for __ractx._raf34a452cCond22() {
		if _raf34a452cRunLoop(1, func() {
			__ractx._raf34a452cLoop23()
		}) {
			return
		}
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cCond30() bool {
	return __ractx.v11 != nil
}
func (__ractx *_raf34a452cCtx) _raf34a452cIfInit31() {
	__ractx.v11 = __ractx.v6.Err()
}
func (__ractx *_raf34a452cCtx) _raf34a452cThen32() {
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v11
		panic(_raf34a452cReturn)
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cIf29() {
	__ractx._raf34a452cIfInit31()
	if __ractx._raf34a452cCond30() {
		__ractx._raf34a452cThen32()
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cCond34() bool {
	return __ractx.v12 != nil
}
func (__ractx *_raf34a452cCtx) _raf34a452cIfInit35() {
	__ractx.v12 = __ractx.v0.loadManyEvents(__ractx.v8)
}
func (__ractx *_raf34a452cCtx) _raf34a452cThen36() {
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v12
		panic(_raf34a452cReturn)
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cIf33() {
	__ractx._raf34a452cIfInit35()
	if __ractx._raf34a452cCond34() {
		__ractx._raf34a452cThen36()
	}
}
