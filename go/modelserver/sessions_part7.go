package modelserver

import "net/http"

func (__ractx *_ra6284670fCtx) _ra6284670fStep19() {
	__ractx.v8, __ractx.v7 = prepareAppend(__ractx.v3.Events)
}
func (__ractx *_ra6284670fCtx) _ra6284670fCond21() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra6284670fCtx) _ra6284670fStep23() {
	writeServiceError(__ractx.v1, __ractx.v7)
}
func (__ractx *_ra6284670fCtx) _ra6284670fThen22() {
	__ractx._ra6284670fStep23()
	{
		panic(_ra6284670fReturn)
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fIf20() {
	if __ractx._ra6284670fCond21() {
		__ractx._ra6284670fThen22()
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fStep24() {
	__ractx.v9 = __ractx.v0.locks.acquire(__ractx.v5)
}
func (__ractx *_ra6284670fCtx) _ra6284670fStep25() {
	__ractx.v6, __ractx.v7 = __ractx.v0.sessions.Load(__ractx.v5)
}
func (__ractx *_ra6284670fCtx) _ra6284670fCond27() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra6284670fCtx) _ra6284670fStep29() {
	writeServiceError(__ractx.v1, storeError(__ractx.v7))
}
func (__ractx *_ra6284670fCtx) _ra6284670fThen28() {
	__ractx._ra6284670fStep29()
	{
		panic(_ra6284670fReturn)
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fIf26() {
	if __ractx._ra6284670fCond27() {
		__ractx._ra6284670fThen28()
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fCond31() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra6284670fCtx) _ra6284670fIfInit32() {
	__ractx.v10 = __ractx.v0.sessions.Append(__ractx.v6, __ractx.v8...)
}
func (__ractx *_ra6284670fCtx) _ra6284670fStep34() {
	writeServiceError(__ractx.v1, storeError(__ractx.v10))
}
func (__ractx *_ra6284670fCtx) _ra6284670fThen33() {
	__ractx._ra6284670fStep34()
	{
		panic(_ra6284670fReturn)
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fIf30() {
	__ractx._ra6284670fIfInit32()
	if __ractx._ra6284670fCond31() {
		__ractx._ra6284670fThen33()
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fStep35() {
	writeJSON(__ractx.v1, http.StatusOK, viewSession(__ractx.v6))
}
