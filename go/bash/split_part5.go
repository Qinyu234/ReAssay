package bash

func (__ractx *_ra4317608bCtx) _ra4317608bStep7() {
	__ractx.v11 = func(i int) (rune, bool) {
		if i+1 < len(__ractx.v8) {
			return __ractx.v8[i+1], true
		}
		return 0, false
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep8() {
	__ractx.v12 = func(i int) bool { return (&reassayLite67da4f9Capture{v0: __ractx}).reassayLite67da4f9(i) }

}
func (__ractx *_ra4317608bCtx) _ra4317608bInit10() {
	__ractx.v13 = 0
}
func (__ractx *_ra4317608bCtx) _ra4317608bCond11() bool {
	return __ractx.v13 < len(__ractx.v8)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep13() {
	__ractx.v14 = __ractx.v8[__ractx.v13]
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase15() bool {
	return __ractx.v14 == ' ' || __ractx.v14 == '\t'
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep17() {
	__ractx.v9(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody16() {
	__ractx._ra4317608bStep17()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase18() bool {
	return __ractx.v14 == '>'
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep20() {
	__ractx.v9(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bCond22() bool {
	return __ractx.v16 && __ractx.v15 == '>'
}
func (__ractx *_ra4317608bCtx) _ra4317608bIfInit23() {
	__ractx.v15, __ractx.v16 = __ractx.v11(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep25() {
	__ractx.v13++
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep26() {
	__ractx.v3 = append(__ractx.v3, Token{Kind: RedirectAppend, Pos: __ractx.v13})
}
func (__ractx *_ra4317608bCtx) _ra4317608bThen24() {
	__ractx._ra4317608bStep25()
	__ractx._ra4317608bStep26()
}
func (__ractx *_ra4317608bCtx) _ra4317608bIf21() {
	__ractx._ra4317608bIfInit23()
	if __ractx._ra4317608bCond22() {
		__ractx._ra4317608bThen24()
		return
	} else {
		__ractx._ra4317608bElse27()
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep28() {
	__ractx.v3 = append(__ractx.v3, Token{Kind: Redirect, Pos: __ractx.v13})
}
func (__ractx *_ra4317608bCtx) _ra4317608bElse27() {
	__ractx._ra4317608bStep28()
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep29() {
	__ractx.v7 = false
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody19() {
	__ractx._ra4317608bStep20()
	__ractx._ra4317608bIf21()
	__ractx._ra4317608bStep29()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase30() bool {
	return __ractx.v14 == '\''
}
