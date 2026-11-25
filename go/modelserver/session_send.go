package modelserver

import (
	"context"
	"reassay/store"
	"strings"
)

func (s *Server) sendSession(ctx context.Context, id string,
	req SendSessionRequest) (result1 *ChatResponse, result2 error) {
	__ractx := &_ra2bc7cd68Ctx{v0: s, v1: ctx, v2: id, v3: req}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_ra2bc7cd68RecoverReturn(value)
	}()
	defer func() {
		_ra2bc7cd68RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2bc7cd68Ctx struct {
	v0     *Server
	v1     context.Context
	v2     string
	v3     SendSessionRequest
	t4     *ChatResponse
	t5     error
	v6     *store.Session
	v7     error
	v8     error
	v9     ChatRequest
	v10    string
	defers []func()
}

func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Step1() {
	__ractx.v6, __ractx.v7 = __ractx.v0.sessions.Load(__ractx.v2)
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Cond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Then4() {
	{
		__ractx.t4, __ractx.t5 = nil, storeError(__ractx.v7)
		panic(_ra2bc7cd68Return)
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68If2() {
	if __ractx._ra2bc7cd68Cond3() {
		__ractx._ra2bc7cd68Then4()
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Cond6() bool {
	return __ractx.v6.Killed()
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Then7() {
	{
		__ractx.t4, __ractx.t5 = nil, storeError(store.ErrKilled)
		panic(_ra2bc7cd68Return)
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68If5() {
	if __ractx._ra2bc7cd68Cond6() {
		__ractx._ra2bc7cd68Then7()
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Cond9() bool {
	return strings.TrimSpace(__ractx.v3.System) == ""
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Then10() {
	{
		__ractx.t4, __ractx.t5 = nil, fail(errInvalid, "system prefix must not be empty")
		panic(_ra2bc7cd68Return)
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68If8() {
	if __ractx._ra2bc7cd68Cond9() {
		__ractx._ra2bc7cd68Then10()
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Cond12() bool {
	return __ractx.v3.ID == ""
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Step14() {
	__ractx.v3.ID = NewRequestID()
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Then13() {
	__ractx._ra2bc7cd68Step14()
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68If11() {
	if __ractx._ra2bc7cd68Cond12() {
		__ractx._ra2bc7cd68Then13()
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Cond16() bool {
	return strings.TrimSpace(__ractx.v3.Prompt) != ""
}
