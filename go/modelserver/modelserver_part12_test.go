package modelserver_test

import (
	"net/http"
	"net/http/httptest"
	"reassay/modelserver"
	"strings"
	"testing"
)

func _ra5ec2e9ebRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5ec2e9ebReturn {
		panic(value)
	}
}
func _ra5ec2e9ebRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5ec2e9ebRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5ec2e9ebRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5ec2e9ebLoop)
	if !_ra5ec2e9ebLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5ec2e9ebLoopMatches(signal _ra5ec2e9ebLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5ec2e9ebAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5ec2e9ebAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestChatStreamsDeltas(t *testing.T) {
	__ractx := &_raee77745cCtx{v0: t}
	defer func() {
		value := recover()
		_raee77745cRecoverReturn(value)
	}()
	defer func() {
		_raee77745cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raee77745cCtx struct {
	v0     *testing.T
	v1     *modelserver.Server
	v2     *fakeVendor
	v3     *httptest.Server
	v4     *http.Response
	v5     []byte
	v6     string
	v7     []string
	v8     *sseFrame
	defers []func()
}

func (__ractx *_raee77745cCtx) _raee77745cStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newServer(__ractx.v0, 2)
}
func (__ractx *_raee77745cCtx) _raee77745cStep2() {
	__ractx.v4, __ractx.v5 = post(__ractx.v0, __ractx.v3,
		__ractx.v1.Token(), chatBody("req-stream", __ractx.v2.URL(), "hello", true))
}
func (__ractx *_raee77745cCtx) _raee77745cCond4() bool {
	return __ractx.v4.StatusCode != http.StatusOK
}
func (__ractx *_raee77745cCtx) _raee77745cStep6() {
	__ractx.v0.Fatalf("status code %d: %s", __ractx.v4.StatusCode, __ractx.v5)
}
func (__ractx *_raee77745cCtx) _raee77745cThen5() {
	__ractx._raee77745cStep6()
}
func (__ractx *_raee77745cCtx) _raee77745cIf3() {
	if __ractx._raee77745cCond4() {
		__ractx._raee77745cThen5()
	}
}
func (__ractx *_raee77745cCtx) _raee77745cCond8() bool {
	return !strings.HasPrefix(__ractx.v6, "text/event-stream")
}
func (__ractx *_raee77745cCtx) _raee77745cIfInit9() {
	__ractx.v6 = __ractx.v4.Header.Get("Content-Type")
}
