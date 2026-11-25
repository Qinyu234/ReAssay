package bash

func (__ractx *_ra4317608bCtx) _ra4317608bIf52() {
	if __ractx._ra4317608bCond53() {
		__ractx._ra4317608bThen54()
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bCond56() bool {
	return __ractx.v8[__ractx.v13] != '\\'
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep58() {
	__ractx.v4.WriteRune(__ractx.v8[__ractx.v13])
}
func (__ractx *_ra4317608bCtx) _ra4317608bThen57() {
	__ractx._ra4317608bStep58()
	panic(_ra4317608bLoop{id: 3, breakLoop: false})
}
func (__ractx *_ra4317608bCtx) _ra4317608bIf55() {
	if __ractx._ra4317608bCond56() {
		__ractx._ra4317608bThen57()
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep59() {
	__ractx.v13++
}
func (__ractx *_ra4317608bCtx) _ra4317608bCond61() bool {
	return __ractx.v13 >= len(__ractx.v8)
}
func (__ractx *_ra4317608bCtx) _ra4317608bThen62() {
	{
		__ractx.t1, __ractx.t2 = nil, errBackslash
		panic(_ra4317608bReturn)
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bIf60() {
	if __ractx._ra4317608bCond61() {
		__ractx._ra4317608bThen62()
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase64() bool {
	return __ractx.t22 == '"'
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep66() {
	__ractx.v4.WriteRune('"')
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody65() {
	__ractx._ra4317608bStep66()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase67() bool {
	return __ractx.t22 == '\\'
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep69() {
	__ractx.v4.WriteRune('\\')
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody68() {
	__ractx._ra4317608bStep69()
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep71() {
	__ractx.v4.WriteRune('\\')
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep72() {
	__ractx.v4.WriteRune(__ractx.v8[__ractx.v13])
}
func (__ractx *_ra4317608bCtx) _ra4317608bSwitchDefault70() {
	__ractx._ra4317608bStep71()
	__ractx._ra4317608bStep72()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase73() {
	if __ractx._ra4317608bCase67() {
		__ractx._ra4317608bCaseBody68()
		return
	} else {
		__ractx._ra4317608bSwitchDefault70()
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase74() {
	if __ractx._ra4317608bCase64() {
		__ractx._ra4317608bCaseBody65()
		return
	} else {
		__ractx._ra4317608bCase73()
	}
}
