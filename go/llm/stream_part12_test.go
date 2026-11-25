package llm

import (
	"strings"
	"testing"
)

func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccIf15() {
	if __ractx._ra3c8f52ccCond16() {
		__ractx._ra3c8f52ccThen17()
	}
}
func (__ractx *_ra3c8f52ccCtx) execute() {
	__ractx._ra3c8f52ccStep1()
	{
		__ractx.v2 = *new([]sseEvent)
	}
	__ractx._ra3c8f52ccStep2()
	__ractx._ra3c8f52ccIf3()
	__ractx._ra3c8f52ccIf7()
	__ractx._ra3c8f52ccIf11()
	__ractx._ra3c8f52ccIf15()
}

var _ra3c8f52ccReturn = &struct{}{}

type _ra3c8f52ccLoop struct {
	id        int
	breakLoop bool
}

func _ra3c8f52ccRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3c8f52ccRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3c8f52ccReturn {
		panic(value)
	}
}
func _ra3c8f52ccRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3c8f52ccRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3c8f52ccRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3c8f52ccLoop)
	if !_ra3c8f52ccLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3c8f52ccLoopMatches(signal _ra3c8f52ccLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3c8f52ccAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3c8f52ccAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestReadSSEWithLoneCarriageReturns(t *testing.T) {
	__ractx := &_raad76629cCtx{v0: t}
	defer func() {
		value := recover()
		_raad76629cRecoverReturn(value)
	}()
	defer func() {
		_raad76629cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raad76629cCtx struct {
	v0     *testing.T
	v1     []sseEvent
	v2     error
	defers []func()
}

func (__ractx *_raad76629cCtx) _raad76629cStep1() {
	__ractx.v2 = readSSE(strings.NewReader("data: a\r\rdata: b\r\r"), func(ev sseEvent) error {
		__ractx.v1 = append(__ractx.v1, ev)
		return nil
	})
}
