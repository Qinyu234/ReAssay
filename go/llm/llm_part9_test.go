package llm

import (
	"net/http/httptest"
	"testing"
)

func (__ractx *_ra1d21d0fbCtx) execute() {
	__ractx._ra1d21d0fbStep1()
	__ractx._ra1d21d0fbStep2()
	__ractx._ra1d21d0fbStep3()
	__ractx._ra1d21d0fbStep4()
	__ractx._ra1d21d0fbIf5()
	__ractx._ra1d21d0fbIf9()
	__ractx._ra1d21d0fbIf13()
	__ractx._ra1d21d0fbStep17()
	__ractx._ra1d21d0fbIf18()
	__ractx._ra1d21d0fbStep22()
	__ractx._ra1d21d0fbRange23()
	__ractx._ra1d21d0fbIf27()
	__ractx._ra1d21d0fbStep31()
	__ractx._ra1d21d0fbIf32()
	__ractx._ra1d21d0fbIf36()
	__ractx._ra1d21d0fbIf40()
}

var _ra1d21d0fbReturn = &struct{}{}

type _ra1d21d0fbLoop struct {
	id        int
	breakLoop bool
}

func _ra1d21d0fbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1d21d0fbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1d21d0fbReturn {
		panic(value)
	}
}
func _ra1d21d0fbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1d21d0fbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1d21d0fbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1d21d0fbLoop)
	if !_ra1d21d0fbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1d21d0fbLoopMatches(signal _ra1d21d0fbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1d21d0fbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1d21d0fbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestOpenAIResponsesCall(t *testing.T) {
	__ractx := &_ra3acacb3dCtx{v0: t}
	defer func() {
		value := recover()
		_ra3acacb3dRecoverReturn(value)
	}()
	defer func() {
		_ra3acacb3dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra3acacb3dCtx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *capture
	v3     *Response
	v4     error
	v5     map[string]any
	defers []func()
}
