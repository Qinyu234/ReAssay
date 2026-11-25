package llm

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

var errStop = fmt.Errorf("stream done")

func streamError(msg string) error {
	return fmt.Errorf("stream error: %s", msg)
}
func Stream(ctx context.Context, c *Client, req Request, onDelta func(string)) (result1 *Response, result2 error) {
	__ractx := &_ra4d7743afCtx{v0: ctx, v1: c, v2: req, v3: onDelta}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_ra4d7743afRecoverReturn(value)
	}()
	defer func() {
		_ra4d7743afRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4d7743afCtx struct {
	v0     context.Context
	v1     *Client
	v2     Request
	v3     func(string)
	t4     *Response
	t5     error
	v6     Vendor
	v7     *http.Request
	v8     error
	v9     *http.Response
	v10    []byte
	v11    *decoder
	defers []func()
	t13    Wire
}

func (__ractx *_ra4d7743afCtx) _ra4d7743afStep1() {
	__ractx.v6, __ractx.v7, __ractx.v8 = prepare(__ractx.v0, __ractx.v1, __ractx.v2, true)
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCond3() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afThen4() {
	{
		__ractx.t4, __ractx.t5 = nil, __ractx.v8
		panic(_ra4d7743afReturn)
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afIf2() {
	if __ractx._ra4d7743afCond3() {
		__ractx._ra4d7743afThen4()
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afStep5() {
	__ractx.v9, __ractx.v8 = httpClient(__ractx.v1).Do(__ractx.v7)
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCond7() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afThen8() {
	{
		__ractx.t4, __ractx.t5 = nil, __ractx.v8
		panic(_ra4d7743afReturn)
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afIf6() {
	if __ractx._ra4d7743afCond7() {
		__ractx._ra4d7743afThen8()
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCond10() bool {
	return __ractx.v9.StatusCode/100 != 2
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afStep12() {
	__ractx.v10, _ = io.ReadAll(io.LimitReader(__ractx.v9.Body, 64<<10))
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afThen11() {
	__ractx._ra4d7743afStep12()
	{
		__ractx.t4, __ractx.t5 = nil, fmt.Errorf("%s %s: %s", __ractx.v2.Provider, __ractx.v9.Status, snippet(__ractx.v10))
		panic(_ra4d7743afReturn)
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afIf9() {
	if __ractx._ra4d7743afCond10() {
		__ractx._ra4d7743afThen11()
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afStep13() {
	__ractx.v11 = &decoder{start: time.Now(), onDelta: __ractx.v3}
}
