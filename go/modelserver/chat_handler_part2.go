package modelserver

func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcThen17() {
	__ractx._ra9ddde6dcStep18()
	{
		panic(_ra9ddde6dcReturn)
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcIf14() {
	__ractx._ra9ddde6dcIfInit16()
	if __ractx._ra9ddde6dcCond15() {
		__ractx._ra9ddde6dcThen17()
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcCond20() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcIfInit21() {
	__ractx.v6 = __ractx.v0.bindChat(&__ractx.v3)
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcStep23() {
	writeServiceError(__ractx.v1, __ractx.v6)
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcThen22() {
	__ractx._ra9ddde6dcStep23()
	{
		panic(_ra9ddde6dcReturn)
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcIf19() {
	__ractx._ra9ddde6dcIfInit21()
	if __ractx._ra9ddde6dcCond20() {
		__ractx._ra9ddde6dcThen22()
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcCond25() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcIfInit26() {
	__ractx.v7 = validateChatRequest(&__ractx.v3)
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcStep28() {
	writeServiceError(__ractx.v1, __ractx.v7)
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcThen27() {
	__ractx._ra9ddde6dcStep28()
	{
		panic(_ra9ddde6dcReturn)
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcIf24() {
	__ractx._ra9ddde6dcIfInit26()
	if __ractx._ra9ddde6dcCond25() {
		__ractx._ra9ddde6dcThen27()
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcCond30() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcIfInit31() {
	__ractx.v8 = __ractx.v0.bindEndpoint(&__ractx.v3)
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcStep33() {
	writeServiceError(__ractx.v1, __ractx.v8)
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcThen32() {
	__ractx._ra9ddde6dcStep33()
	{
		panic(_ra9ddde6dcReturn)
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcIf29() {
	__ractx._ra9ddde6dcIfInit31()
	if __ractx._ra9ddde6dcCond30() {
		__ractx._ra9ddde6dcThen32()
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcStep34() {
	__ractx.v0.serveChat(__ractx.v1, __ractx.v2, __ractx.v3)
}
