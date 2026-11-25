package modelserver

import (
	"net/http"
	"reassay/localtoken"
)

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	__ractx := &_ra9ddde6dcCtx{v0: s, v1: w, v2: r}
	defer func() {
		value := recover()
		_ra9ddde6dcRecoverReturn(value)
	}()
	defer func() {
		_ra9ddde6dcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9ddde6dcCtx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     *http.Request
	v3     ChatRequest
	v4     error
	v5     error
	v6     error
	v7     error
	v8     error
	defers []func()
}

func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcCond2() bool {
	return __ractx.v2.Method != http.MethodPost
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcStep4() {
	writeError(__ractx.v1, http.StatusMethodNotAllowed, "/v1/chat accepts POST only")
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcThen3() {
	__ractx._ra9ddde6dcStep4()
	{
		panic(_ra9ddde6dcReturn)
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcIf1() {
	if __ractx._ra9ddde6dcCond2() {
		__ractx._ra9ddde6dcThen3()
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcCond6() bool {
	return !localtoken.Check(__ractx.v2, __ractx.v0.token)
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcStep8() {
	writeError(__ractx.v1, http.StatusUnauthorized, "Authorization: Bearer <token> is required")
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcThen7() {
	__ractx._ra9ddde6dcStep8()
	{
		panic(_ra9ddde6dcReturn)
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcIf5() {
	if __ractx._ra9ddde6dcCond6() {
		__ractx._ra9ddde6dcThen7()
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcCond10() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcIfInit11() {
	__ractx.v4 = decodeJSON(__ractx.v2, &__ractx.v3)
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcStep13() {
	writeServiceError(__ractx.v1, __ractx.v4)
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcThen12() {
	__ractx._ra9ddde6dcStep13()
	{
		panic(_ra9ddde6dcReturn)
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcIf9() {
	__ractx._ra9ddde6dcIfInit11()
	if __ractx._ra9ddde6dcCond10() {
		__ractx._ra9ddde6dcThen12()
	}
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcCond15() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcIfInit16() {
	__ractx.v5 = validateChatIdentity(&__ractx.v3)
}
func (__ractx *_ra9ddde6dcCtx) _ra9ddde6dcStep18() {
	writeServiceError(__ractx.v1, __ractx.v5)
}
