package llm

import (
	"context"
	"fmt"
	"net/http"
)

func prepare(ctx context.Context, c *Client, req Request,
	stream bool) (result1 Vendor, result2 *http.Request, result3 error) {
	__ractx := &_raa38b95f2Ctx{v0: ctx, v1: c, v2: req, v3: stream}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		result3 = __ractx.t6
		_raa38b95f2RecoverReturn(value)
	}()
	defer func() {
		_raa38b95f2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa38b95f2Ctx struct {
	v0     context.Context
	v1     *Client
	v2     Request
	v3     bool
	t4     Vendor
	t5     *http.Request
	t6     error
	v7     Vendor
	v8     error
	v9     []byte
	v10    string
	v11    string
	v12    *http.Request
	v13    string
	defers []func()
	t15    authKind
}

func (__ractx *_raa38b95f2Ctx) _raa38b95f2Cond2() bool {
	return __ractx.v1 == nil
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Step4() {
	__ractx.v1 = NewClient()
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Then3() {
	__ractx._raa38b95f2Step4()
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2If1() {
	if __ractx._raa38b95f2Cond2() {
		__ractx._raa38b95f2Then3()
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Cond6() bool {
	return __ractx.v2.Model == ""
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Then7() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = Vendor{}, nil, fmt.Errorf("no model")
		panic(_raa38b95f2Return)
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2If5() {
	if __ractx._raa38b95f2Cond6() {
		__ractx._raa38b95f2Then7()
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Cond9() bool {
	return len(__ractx.v2.Messages) == 0 && __ractx.v2.System == ""
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Then10() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = Vendor{}, nil, fmt.Errorf("no messages to send")
		panic(_raa38b95f2Return)
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2If8() {
	if __ractx._raa38b95f2Cond9() {
		__ractx._raa38b95f2Then10()
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Step11() {
	__ractx.v7, __ractx.v8 = resolve(__ractx.v2.Provider)
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Cond13() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Then14() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = Vendor{}, nil, __ractx.v8
		panic(_raa38b95f2Return)
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2If12() {
	if __ractx._raa38b95f2Cond13() {
		__ractx._raa38b95f2Then14()
	}
}
