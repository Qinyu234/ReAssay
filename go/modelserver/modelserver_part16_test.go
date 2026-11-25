package modelserver_test

import (
	"net/http"
	"net/http/httptest"
	"reassay/modelserver"
	"testing"
)

func (__ractx *_ra4223e200Ctx) execute() {
	__ractx._ra4223e200Step1()
	{
		__ractx.v4 = *new([]string)
	}
	{
		__ractx.v5 = *new(*sseFrame)
	}
	__ractx._ra4223e200Range2()
	{
		__ractx.t2, __ractx.t3 = __ractx.v4, __ractx.v5
		panic(_ra4223e200Return)
	}
}

var _ra4223e200Return = &struct{}{}

type _ra4223e200Loop struct {
	id        int
	breakLoop bool
}

func _ra4223e200RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4223e200RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4223e200Return {
		panic(value)
	}
}
func _ra4223e200RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4223e200RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4223e200RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4223e200Loop)
	if !_ra4223e200LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4223e200LoopMatches(signal _ra4223e200Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4223e200All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4223e200Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSameIDReplaysWithoutCallingVendor(t *testing.T) {
	__ractx := &_rab7020523Ctx{v0: t}
	defer func() {
		value := recover()
		_rab7020523RecoverReturn(value)
	}()
	defer func() {
		_rab7020523RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab7020523Ctx struct {
	v0     *testing.T
	v1     *modelserver.Server
	v2     *fakeVendor
	v3     *httptest.Server
	v4     string
	v5     *http.Response
	v6     []byte
	v7     *http.Response
	v8     []byte
	v9     modelserver.ChatResponse
	v10    error
	defers []func()
}

func (__ractx *_rab7020523Ctx) _rab7020523Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newServer(__ractx.v0, 2)
}
