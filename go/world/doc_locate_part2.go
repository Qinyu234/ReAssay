package world

func (__ractx *_racb3d45d8Ctx) _racb3d45d8For11() {
	__ractx._racb3d45d8Init12()
	for __ractx._racb3d45d8Cond13() {
		if _racb3d45d8RunLoop(1, func() {
			__ractx._racb3d45d8Loop14()
		}) {
			return
		}
		__ractx._racb3d45d8Post19()
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Then10() {
	__ractx._racb3d45d8For11()
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8If8() {
	if __ractx._racb3d45d8Cond9() {
		__ractx._racb3d45d8Then10()
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Then7() {
	{
		__ractx.v8 = *new([]int)
	}
	__ractx._racb3d45d8If8()
	{
		__ractx.t4, __ractx.t5 = pickUnique(__ractx.v8, __ractx.v3, errGoneReplaced)
		panic(_racb3d45d8Return)
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8If5() {
	if __ractx._racb3d45d8Cond6() {
		__ractx._racb3d45d8Then7()
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Step20() {
	__ractx.v10, __ractx.v11, __ractx.v7 = DecodeAnchor(__ractx.v2)
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Cond22() bool {
	return __ractx.v7 != nil
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Then23() {
	{
		__ractx.t4, __ractx.t5 = 0, __ractx.v7
		panic(_racb3d45d8Return)
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8If21() {
	if __ractx._racb3d45d8Cond22() {
		__ractx._racb3d45d8Then23()
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Cond25() bool {
	return !__ractx.v11
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Then26() {
	{
		__ractx.t4, __ractx.t5 = 0, nil
		panic(_racb3d45d8Return)
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8If24() {
	if __ractx._racb3d45d8Cond25() {
		__ractx._racb3d45d8Then26()
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8RangeValue28() {
	__ractx.t18 = __ractx.v0.Lines
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Cond31() bool {
	return __ractx.v14 == __ractx.v10
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Step33() {
	__ractx.v12 = append(__ractx.v12, __ractx.v13+1)
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Then32() {
	__ractx._racb3d45d8Step33()
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8If30() {
	if __ractx._racb3d45d8Cond31() {
		__ractx._racb3d45d8Then32()
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Loop29() {
	__ractx._racb3d45d8If30()
}
