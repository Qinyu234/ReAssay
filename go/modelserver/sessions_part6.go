package modelserver

import (
	"net/http"
	"reassay/store"
)

type _ra6284670fCtx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     *http.Request
	v3     AppendSessionRequest
	v4     error
	v5     string
	v6     *store.Session
	v7     error
	v8     []store.Event
	v9     func()
	v10    error
	defers []func()
}

func (__ractx *_ra6284670fCtx) _ra6284670fCond2() bool {
	return !__ractx.v0.require(__ractx.v1, __ractx.v2)
}
func (__ractx *_ra6284670fCtx) _ra6284670fThen3() {
	{
		panic(_ra6284670fReturn)
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fIf1() {
	if __ractx._ra6284670fCond2() {
		__ractx._ra6284670fThen3()
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fCond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra6284670fCtx) _ra6284670fIfInit6() {
	__ractx.v4 = decodeJSON(__ractx.v2, &__ractx.v3)
}
func (__ractx *_ra6284670fCtx) _ra6284670fStep8() {
	writeServiceError(__ractx.v1, __ractx.v4)
}
func (__ractx *_ra6284670fCtx) _ra6284670fThen7() {
	__ractx._ra6284670fStep8()
	{
		panic(_ra6284670fReturn)
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fIf4() {
	__ractx._ra6284670fIfInit6()
	if __ractx._ra6284670fCond5() {
		__ractx._ra6284670fThen7()
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fStep9() {
	__ractx.v5 = __ractx.v2.PathValue("id")
}
func (__ractx *_ra6284670fCtx) _ra6284670fStep10() {
	__ractx.v6, __ractx.v7 = __ractx.v0.sessions.Load(__ractx.v5)
}
func (__ractx *_ra6284670fCtx) _ra6284670fCond12() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra6284670fCtx) _ra6284670fStep14() {
	writeServiceError(__ractx.v1, storeError(__ractx.v7))
}
func (__ractx *_ra6284670fCtx) _ra6284670fThen13() {
	__ractx._ra6284670fStep14()
	{
		panic(_ra6284670fReturn)
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fIf11() {
	if __ractx._ra6284670fCond12() {
		__ractx._ra6284670fThen13()
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fCond16() bool {
	return __ractx.v6.Killed()
}
func (__ractx *_ra6284670fCtx) _ra6284670fStep18() {
	writeServiceError(__ractx.v1, storeError(store.ErrKilled))
}
func (__ractx *_ra6284670fCtx) _ra6284670fThen17() {
	__ractx._ra6284670fStep18()
	{
		panic(_ra6284670fReturn)
	}
}
func (__ractx *_ra6284670fCtx) _ra6284670fIf15() {
	if __ractx._ra6284670fCond16() {
		__ractx._ra6284670fThen17()
	}
}
