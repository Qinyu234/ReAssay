package modelserver

import (
	"net/http"
	"reassay/store"
)

func (s *Server) handleSessionCreate(w http.ResponseWriter, r *http.Request) {
	__ractx := &_ra411d9efeCtx{v0: s, v1: w, v2: r}
	defer func() {
		value := recover()
		_ra411d9efeRecoverReturn(value)
	}()
	defer func() {
		_ra411d9efeRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra411d9efeCtx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     *http.Request
	v3     CreateSessionRequest
	v4     error
	v5     *store.Session
	v6     error
	defers []func()
}

func (__ractx *_ra411d9efeCtx) _ra411d9efeCond2() bool {
	return !__ractx.v0.require(__ractx.v1, __ractx.v2)
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeThen3() {
	{
		panic(_ra411d9efeReturn)
	}
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeIf1() {
	if __ractx._ra411d9efeCond2() {
		__ractx._ra411d9efeThen3()
	}
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeCond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeIfInit6() {
	__ractx.v4 = decodeJSON(__ractx.v2, &__ractx.v3)
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeStep8() {
	writeServiceError(__ractx.v1, __ractx.v4)
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeThen7() {
	__ractx._ra411d9efeStep8()
	{
		panic(_ra411d9efeReturn)
	}
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeIf4() {
	__ractx._ra411d9efeIfInit6()
	if __ractx._ra411d9efeCond5() {
		__ractx._ra411d9efeThen7()
	}
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeStep9() {
	__ractx.v5, __ractx.v6 = __ractx.v0.sessions.Create(__ractx.v3.Cwd, __ractx.v3.Provider, __ractx.v3.Model)
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeCond11() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeStep13() {
	writeServiceError(__ractx.v1, storeError(__ractx.v6))
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeThen12() {
	__ractx._ra411d9efeStep13()
	{
		panic(_ra411d9efeReturn)
	}
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeIf10() {
	if __ractx._ra411d9efeCond11() {
		__ractx._ra411d9efeThen12()
	}
}
func (__ractx *_ra411d9efeCtx) _ra411d9efeStep14() {
	writeJSON(__ractx.v1, http.StatusCreated, summarizeSession(__ractx.v5))
}
func (__ractx *_ra411d9efeCtx) execute() {
	__ractx._ra411d9efeIf1()
	{
		__ractx.v3 = *new(CreateSessionRequest)
	}
	__ractx._ra411d9efeIf4()
	__ractx._ra411d9efeStep9()
	__ractx._ra411d9efeIf10()
	__ractx._ra411d9efeStep14()
}

var _ra411d9efeReturn = &struct{}{}
