package llm

import (
	"net/http/httptest"
	"testing"
)

func (__ractx *_rafca5724cCtx) execute() {
	__ractx._rafca5724cStep1()
	__ractx._rafca5724cStep2()
	__ractx._rafca5724cStep3()
	__ractx._rafca5724cIf4()
	__ractx._rafca5724cIf8()
	__ractx._rafca5724cIf12()
	__ractx._rafca5724cIf16()
	__ractx._rafca5724cStep20()
	__ractx._rafca5724cIf21()
	__ractx._rafca5724cIf25()
	__ractx._rafca5724cIf29()
	__ractx._rafca5724cIf33()
}

var _rafca5724cReturn = &struct{}{}

type _rafca5724cLoop struct {
	id        int
	breakLoop bool
}

func _rafca5724cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafca5724cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafca5724cReturn {
		panic(value)
	}
}
func _rafca5724cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafca5724cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafca5724cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafca5724cLoop)
	if !_rafca5724cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafca5724cLoopMatches(signal _rafca5724cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafca5724cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafca5724cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestGeminiCall(t *testing.T) {
	__ractx := &_ra1d21d0fbCtx{v0: t}
	defer func() {
		value := recover()
		_ra1d21d0fbRecoverReturn(value)
	}()
	defer func() {
		_ra1d21d0fbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1d21d0fbCtx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *capture
	v3     float64
	v4     *Response
	v5     error
	v6     map[string]any
	v7     []string
	v8     any
	v9     map[string]any
	defers []func()
	t11    []any
}
