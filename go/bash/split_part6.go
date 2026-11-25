package bash

func (__ractx *_ra4317608bCtx) _ra4317608bStep32() {
	__ractx.v10(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep35() {
	__ractx.v13++
}
func (__ractx *_ra4317608bCtx) _ra4317608bCond37() bool {
	return __ractx.v13 >= len(__ractx.v8)
}
func (__ractx *_ra4317608bCtx) _ra4317608bThen38() {
	{
		__ractx.t1, __ractx.t2 = nil, errSingle
		panic(_ra4317608bReturn)
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bIf36() {
	if __ractx._ra4317608bCond37() {
		__ractx._ra4317608bThen38()
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bCond40() bool {
	return __ractx.v8[__ractx.v13] == '\''
}
func (__ractx *_ra4317608bCtx) _ra4317608bThen41() {
	panic(_ra4317608bLoop{id: 2, breakLoop: true})
}
func (__ractx *_ra4317608bCtx) _ra4317608bIf39() {
	if __ractx._ra4317608bCond40() {
		__ractx._ra4317608bThen41()
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep42() {
	__ractx.v4.WriteRune(__ractx.v8[__ractx.v13])
}
func (__ractx *_ra4317608bCtx) _ra4317608bLoop34() {
	__ractx._ra4317608bStep35()
	__ractx._ra4317608bIf36()
	__ractx._ra4317608bIf39()
	__ractx._ra4317608bStep42()
}
func (__ractx *_ra4317608bCtx) _ra4317608bFor33() {
	for {
		if _ra4317608bRunLoop(2, func() {
			__ractx._ra4317608bLoop34()
		}) {
			return
		}
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody31() {
	__ractx._ra4317608bStep32()
	__ractx._ra4317608bFor33()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase43() bool {
	return __ractx.v14 == '"'
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep45() {
	__ractx.v10(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep48() {
	__ractx.v13++
}
func (__ractx *_ra4317608bCtx) _ra4317608bCond50() bool {
	return __ractx.v13 >= len(__ractx.v8)
}
func (__ractx *_ra4317608bCtx) _ra4317608bThen51() {
	{
		__ractx.t1, __ractx.t2 = nil, errDouble
		panic(_ra4317608bReturn)
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bIf49() {
	if __ractx._ra4317608bCond50() {
		__ractx._ra4317608bThen51()
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bCond53() bool {
	return __ractx.v8[__ractx.v13] == '"'
}
func (__ractx *_ra4317608bCtx) _ra4317608bThen54() {
	panic(_ra4317608bLoop{id: 3, breakLoop: true})
}
