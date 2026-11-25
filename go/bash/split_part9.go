package bash

func (__ractx *_ra4317608bCtx) _ra4317608bStep92() {
	__ractx.v7 = false
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody89() {
	__ractx._ra4317608bStep90()
	__ractx._ra4317608bStep91()
	__ractx._ra4317608bStep92()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase93() bool {
	return _raAll(func() bool {
		return __ractx.v14 == '!'
	}, func() bool {
		return __ractx.v7
	}, func() bool {
		return __ractx.v12(__ractx.v13)
	})
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep95() {
	__ractx.v9(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep96() {
	__ractx.v3 = append(__ractx.v3, Token{Kind: Bang, Pos: __ractx.v13})
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody94() {
	__ractx._ra4317608bStep95()
	__ractx._ra4317608bStep96()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase97() bool {
	return _raAll(func() bool {
		return __ractx.v14 == '{'
	}, func() bool {
		return __ractx.v7
	}, func() bool {
		return __ractx.v12(__ractx.v13)
	})
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep99() {
	__ractx.v9(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep100() {
	__ractx.v3 = append(__ractx.v3, Token{Kind: LBrace, Pos: __ractx.v13})
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep101() {
	__ractx.v7 = true
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody98() {
	__ractx._ra4317608bStep99()
	__ractx._ra4317608bStep100()
	__ractx._ra4317608bStep101()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase102() bool {
	return __ractx.v14 == '}' && __ractx.v12(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep104() {
	__ractx.v9(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep105() {
	__ractx.v3 = append(__ractx.v3, Token{Kind: RBrace, Pos: __ractx.v13})
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep106() {
	__ractx.v7 = false
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody103() {
	__ractx._ra4317608bStep104()
	__ractx._ra4317608bStep105()
	__ractx._ra4317608bStep106()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase107() bool {
	return __ractx.v14 == '|'
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep109() {
	__ractx.v9(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bCond111() bool {
	return __ractx.v18 && __ractx.v17 == '|'
}
func (__ractx *_ra4317608bCtx) _ra4317608bIfInit112() {
	__ractx.v17, __ractx.v18 = __ractx.v11(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep114() {
	__ractx.v3 = append(__ractx.v3, Token{Kind: Or, Pos: __ractx.v13})
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep115() {
	__ractx.v13++
}
func (__ractx *_ra4317608bCtx) _ra4317608bThen113() {
	__ractx._ra4317608bStep114()
	__ractx._ra4317608bStep115()
}
