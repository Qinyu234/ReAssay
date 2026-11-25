package llm

import (
	"net/http/httptest"
	"testing"
)

func (__ractx *_ra91e8087fCtx) _ra91e8087fThen30() {
	__ractx._ra91e8087fStep31()
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fIf28() {
	if __ractx._ra91e8087fCond29() {
		__ractx._ra91e8087fThen30()
	}
}
func (__ractx *_ra91e8087fCtx) execute() {
	__ractx._ra91e8087fStep1()
	__ractx._ra91e8087fStep2()
	__ractx._ra91e8087fStep3()
	__ractx._ra91e8087fIf4()
	__ractx._ra91e8087fIf8()
	__ractx._ra91e8087fIf12()
	__ractx._ra91e8087fIf16()
	__ractx._ra91e8087fIf20()
	__ractx._ra91e8087fIf24()
	__ractx._ra91e8087fIf28()
}

var _ra91e8087fReturn = &struct{}{}

type _ra91e8087fLoop struct {
	id        int
	breakLoop bool
}

func _ra91e8087fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra91e8087fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra91e8087fReturn {
		panic(value)
	}
}
func _ra91e8087fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra91e8087fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra91e8087fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra91e8087fLoop)
	if !_ra91e8087fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra91e8087fLoopMatches(signal _ra91e8087fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra91e8087fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra91e8087fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestStreamOpenAIResponses(t *testing.T) {
	__ractx := &_ra6afced61Ctx{v0: t}
	defer func() {
		value := recover()
		_ra6afced61RecoverReturn(value)
	}()
	defer func() {
		_ra6afced61RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6afced61Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *capture
	v3     *Response
	v4     error
	v5     map[string]any
	defers []func()
}
