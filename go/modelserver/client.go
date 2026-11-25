package modelserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

const maxErrorBody = 8 << 10
const maxErrorChars = 400

func (c *Client) Chat(ctx context.Context, req ChatRequest) (result1 *ChatResponse, result2 error) {
	__ractx := &_racd27a7bdCtx{v0: c, v1: ctx, v2: req}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_racd27a7bdRecoverReturn(value)
	}()
	defer func() {
		_racd27a7bdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _racd27a7bdCtx struct {
	v0     *Client
	v1     context.Context
	v2     ChatRequest
	t3     *ChatResponse
	t4     error
	v5     []byte
	v6     error
	v7     string
	v8     *http.Request
	v9     string
	v10    *http.Client
	v11    *http.Response
	v12    []byte
	v13    ChatResponse
	v14    error
	defers []func()
}

func (__ractx *_racd27a7bdCtx) _racd27a7bdCond2() bool {
	return __ractx.v0 == nil || strings.TrimSpace(__ractx.v0.BaseURL) == ""
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdThen3() {
	{
		__ractx.t3, __ractx.t4 = nil, errors.New("modelserver: no service address configured")
		panic(_racd27a7bdReturn)
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdIf1() {
	if __ractx._racd27a7bdCond2() {
		__ractx._racd27a7bdThen3()
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdCond5() bool {
	return strings.TrimSpace(__ractx.v2.ID) == ""
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdThen6() {
	{
		__ractx.t3, __ractx.t4 = nil,
			errors.New("modelserver: request must carry an id (it is the idempotency"+
				" key; without it a resend may be billed twice)")
		panic(_racd27a7bdReturn)
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdIf4() {
	if __ractx._racd27a7bdCond5() {
		__ractx._racd27a7bdThen6()
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdStep7() {
	__ractx.v2.Stream = false
	__ractx.v5, __ractx.v6 = json.Marshal(__ractx.v2)
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdCond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdThen10() {
	{
		__ractx.t3, __ractx.t4 = nil, fmt.Errorf("modelserver: failed to serialize request: %w", __ractx.v6)
		panic(_racd27a7bdReturn)
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdIf8() {
	if __ractx._racd27a7bdCond9() {
		__ractx._racd27a7bdThen10()
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdStep11() {
	__ractx.v7 = strings.TrimRight(__ractx.v0.BaseURL, "/") + "/v1/chat"
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdStep12() {
	__ractx.v8, __ractx.v6 = http.NewRequestWithContext(__ractx.v1,
		http.MethodPost, __ractx.v7, bytes.NewReader(__ractx.v5))
}
