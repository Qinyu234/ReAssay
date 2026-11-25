package llm

import (
	"context"
	"net/http"
)

var _rabfb158c1Return = &struct{}{}

type _rabfb158c1Loop struct {
	id        int
	breakLoop bool
}

func _rabfb158c1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabfb158c1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabfb158c1Return {
		panic(value)
	}
}
func _rabfb158c1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabfb158c1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabfb158c1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabfb158c1Loop)
	if !_rabfb158c1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabfb158c1LoopMatches(signal _rabfb158c1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabfb158c1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabfb158c1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func Call(ctx context.Context, c *Client, req Request) (result1 *Response, result2 error) {
	__ractx := &_raa17adabCtx{v0: ctx, v1: c, v2: req}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_raa17adabRecoverReturn(value)
	}()
	defer func() {
		_raa17adabRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa17adabCtx struct {
	v0     context.Context
	v1     *Client
	v2     Request
	t3     *Response
	t4     error
	v5     Vendor
	v6     *http.Request
	v7     error
	v8     []byte
	v9     *Response
	defers []func()
}

func (__ractx *_raa17adabCtx) _raa17adabStep1() {
	__ractx.v5, __ractx.v6, __ractx.v7 = prepare(__ractx.v0, __ractx.v1, __ractx.v2, false)
}
func (__ractx *_raa17adabCtx) _raa17adabCond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raa17adabCtx) _raa17adabThen4() {
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v7
		panic(_raa17adabReturn)
	}
}
