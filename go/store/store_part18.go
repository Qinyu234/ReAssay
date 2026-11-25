package store

func (__ractx *_ra35bcb1daCtx) _ra35bcb1daCond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daThen7() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v5
		panic(_ra35bcb1daReturn)
	}
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daIf5() {
	if __ractx._ra35bcb1daCond6() {
		__ractx._ra35bcb1daThen7()
	}
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daStep8() {
	__ractx.v6 = []*Session{}
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daCond10() bool {
	return __ractx.v4.Next()
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daStep12() {
	__ractx.v7, __ractx.v8 = scanSession(__ractx.v0, __ractx.v4)
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daCond14() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daThen15() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v8
		panic(_ra35bcb1daReturn)
	}
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daIf13() {
	if __ractx._ra35bcb1daCond14() {
		__ractx._ra35bcb1daThen15()
	}
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daStep16() {
	__ractx.v6 = append(__ractx.v6, __ractx.v7)
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daLoop11() {
	__ractx._ra35bcb1daStep12()
	__ractx._ra35bcb1daIf13()
	__ractx._ra35bcb1daStep16()
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daFor9() {
	for __ractx._ra35bcb1daCond10() {
		if _ra35bcb1daRunLoop(1, func() {
			__ractx._ra35bcb1daLoop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daCond18() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daIfInit19() {
	__ractx.v9 = __ractx.v4.Err()
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daThen20() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v9
		panic(_ra35bcb1daReturn)
	}
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daIf17() {
	__ractx._ra35bcb1daIfInit19()
	if __ractx._ra35bcb1daCond18() {
		__ractx._ra35bcb1daThen20()
	}
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daRangeValue22() {
	__ractx.t13 = __ractx.v6
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daCond25() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daIfInit26() {
	__ractx.v11 = __ractx.v0.loadEvents(__ractx.v10)
}
