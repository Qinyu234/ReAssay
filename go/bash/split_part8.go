package bash

func (__ractx *_ra4317608bCtx) _ra4317608bSwitch63() {
	__ractx.t22 = __ractx.v8[__ractx.v13]
	__ractx._ra4317608bCase74()
}
func (__ractx *_ra4317608bCtx) _ra4317608bLoop47() {
	__ractx._ra4317608bStep48()
	__ractx._ra4317608bIf49()
	__ractx._ra4317608bIf52()
	__ractx._ra4317608bIf55()
	__ractx._ra4317608bStep59()
	__ractx._ra4317608bIf60()
	__ractx._ra4317608bSwitch63()
}
func (__ractx *_ra4317608bCtx) _ra4317608bFor46() {
	for {
		if _ra4317608bRunLoop(3, func() {
			__ractx._ra4317608bLoop47()
		}) {
			return
		}
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody44() {
	__ractx._ra4317608bStep45()
	__ractx._ra4317608bFor46()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase75() bool {
	return __ractx.v14 == '\\'
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep77() {
	__ractx.v10(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep78() {
	__ractx.v13++
}
func (__ractx *_ra4317608bCtx) _ra4317608bCond80() bool {
	return __ractx.v13 >= len(__ractx.v8)
}
func (__ractx *_ra4317608bCtx) _ra4317608bThen81() {
	{
		__ractx.t1, __ractx.t2 = nil, errBackslash
		panic(_ra4317608bReturn)
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bIf79() {
	if __ractx._ra4317608bCond80() {
		__ractx._ra4317608bThen81()
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep82() {
	__ractx.v4.WriteRune(__ractx.v8[__ractx.v13])
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody76() {
	__ractx._ra4317608bStep77()
	__ractx._ra4317608bStep78()
	__ractx._ra4317608bIf79()
	__ractx._ra4317608bStep82()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase83() bool {
	return __ractx.v14 == '('
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep85() {
	__ractx.v9(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep86() {
	__ractx.v3 = append(__ractx.v3, Token{Kind: LParen, Pos: __ractx.v13})
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep87() {
	__ractx.v7 = true
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody84() {
	__ractx._ra4317608bStep85()
	__ractx._ra4317608bStep86()
	__ractx._ra4317608bStep87()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase88() bool {
	return __ractx.v14 == ')'
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep90() {
	__ractx.v9(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep91() {
	__ractx.v3 = append(__ractx.v3, Token{Kind: RParen, Pos: __ractx.v13})
}
