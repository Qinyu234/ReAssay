package bash

func (__ractx *_ra4317608bCtx) _ra4317608bIf110() {
	__ractx._ra4317608bIfInit112()
	if __ractx._ra4317608bCond111() {
		__ractx._ra4317608bThen113()
		return
	} else {
		__ractx._ra4317608bElse116()
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep117() {
	__ractx.v3 = append(__ractx.v3, Token{Kind: Pipe, Pos: __ractx.v13})
}
func (__ractx *_ra4317608bCtx) _ra4317608bElse116() {
	__ractx._ra4317608bStep117()
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep118() {
	__ractx.v7 = true
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody108() {
	__ractx._ra4317608bStep109()
	__ractx._ra4317608bIf110()
	__ractx._ra4317608bStep118()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase119() bool {
	return __ractx.v14 == '&'
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep121() {
	__ractx.v9(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bCond123() bool {
	return __ractx.v20 && __ractx.v19 == '&'
}
func (__ractx *_ra4317608bCtx) _ra4317608bIfInit124() {
	__ractx.v19, __ractx.v20 = __ractx.v11(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep126() {
	__ractx.v3 = append(__ractx.v3, Token{Kind: And, Pos: __ractx.v13})
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep127() {
	__ractx.v13++
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep128() {
	__ractx.v7 = true
}
func (__ractx *_ra4317608bCtx) _ra4317608bThen125() {
	__ractx._ra4317608bStep126()
	__ractx._ra4317608bStep127()
	__ractx._ra4317608bStep128()
	panic(_ra4317608bLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra4317608bCtx) _ra4317608bIf122() {
	__ractx._ra4317608bIfInit124()
	if __ractx._ra4317608bCond123() {
		__ractx._ra4317608bThen125()
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody120() {
	__ractx._ra4317608bStep121()
	__ractx._ra4317608bIf122()
	{
		__ractx.t1, __ractx.t2 = nil, errBackground
		panic(_ra4317608bReturn)
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase129() bool {
	return __ractx.v14 == ';'
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep131() {
	__ractx.v9(__ractx.v13)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep132() {
	__ractx.v3 = append(__ractx.v3, Token{Kind: Semi, Pos: __ractx.v13})
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep133() {
	__ractx.v7 = true
}
func (__ractx *_ra4317608bCtx) _ra4317608bCaseBody130() {
	__ractx._ra4317608bStep131()
	__ractx._ra4317608bStep132()
	__ractx._ra4317608bStep133()
}
func (__ractx *_ra4317608bCtx) _ra4317608bCase134() bool {
	return _raAll(func() bool {
		return __ractx.v14 == '$'
	}, func() bool {
		return __ractx.v13+1 < len(__ractx.v8)
	}, func() bool {
		return isExpansionStart(__ractx.v8[__ractx.v13+1])
	})
}
