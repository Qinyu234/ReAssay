package modelserver_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func (__ractx *_ra4da2650bCtx) execute() {
	__ractx._ra4da2650bStep1()
	__ractx._ra4da2650bIf2()
	__ractx._ra4da2650bStep5()
	__ractx._ra4da2650bIf6()
	__ractx._ra4da2650bStep10()
	__ractx._ra4da2650bIf11()
	{
		deferFn := __ractx.v8.Body.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra4da2650bStep14()
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = __ractx.v8, __ractx.v9, __ractx.v7
		panic(_ra4da2650bReturn)
	}
}

var _ra4da2650bReturn = &struct{}{}

type _ra4da2650bLoop struct {
	id        int
	breakLoop bool
}

func _ra4da2650bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4da2650bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4da2650bReturn {
		panic(value)
	}
}
func _ra4da2650bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4da2650bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4da2650bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4da2650bLoop)
	if !_ra4da2650bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4da2650bLoopMatches(signal _ra4da2650bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4da2650bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4da2650bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func post(t *testing.T, front *httptest.Server, token, body string) (*http.Response, []byte) {
	t.Helper()
	response, raw, err := send(front, token, body)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	return response, raw
}
func TestChatNonStream(t *testing.T) {
	__ractx := &_ra5ec2e9ebCtx{v0: t}
	defer func() {
		value := recover()
		_ra5ec2e9ebRecoverReturn(value)
	}()
	defer func() {
		_ra5ec2e9ebRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
