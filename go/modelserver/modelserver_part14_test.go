package modelserver_test

import (
	"reassay/modelserver"
	"strings"
	"testing"
)

var _raee77745cReturn = &struct{}{}

type _raee77745cLoop struct {
	id        int
	breakLoop bool
}

func _raee77745cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raee77745cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raee77745cReturn {
		panic(value)
	}
}
func _raee77745cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raee77745cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raee77745cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raee77745cLoop)
	if !_raee77745cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raee77745cLoopMatches(signal _raee77745cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raee77745cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raee77745cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

type sseFrame struct {
	Done     bool                     `json:"done"`
	Response modelserver.ChatResponse `json:"response"`
	Error    string                   `json:"error"`
	Delta    string                   `json:"delta"`
}

func parseSSE(t *testing.T, body string) (result1 []string, result2 *sseFrame) {
	__ractx := &_ra4223e200Ctx{v0: t, v1: body}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra4223e200RecoverReturn(value)
	}()
	defer func() {
		_ra4223e200RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4223e200Ctx struct {
	v0     *testing.T
	v1     string
	t2     []string
	t3     *sseFrame
	v4     []string
	v5     *sseFrame
	v6     string
	v7     sseFrame
	v8     error
	v9     sseFrame
	defers []func()
	t11    []string
}

func (__ractx *_ra4223e200Ctx) _ra4223e200Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra4223e200Ctx) _ra4223e200RangeValue3() {
	__ractx.t11 = strings.Split(__ractx.v1, "\n")
}
