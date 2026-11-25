package llm

import "fmt"

func (__ractx *_ra4d7743afCtx) _ra4d7743afThen35() {
	{
		__ractx.t4, __ractx.t5 = nil, __ractx.v8
		panic(_ra4d7743afReturn)
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afIf33() {
	if __ractx._ra4d7743afCond34() {
		__ractx._ra4d7743afThen35()
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCond37() bool {
	return __ractx.v11.text.Len() == 0 && len(__ractx.v11.parts) == 0
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afThen38() {
	{
		__ractx.t4, __ractx.t5 = nil, fmt.Errorf("the stream ended without receiving any text")
		panic(_ra4d7743afReturn)
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afIf36() {
	if __ractx._ra4d7743afCond37() {
		__ractx._ra4d7743afThen38()
	}
}
func (__ractx *_ra4d7743afCtx) execute() {
	__ractx._ra4d7743afStep1()
	__ractx._ra4d7743afIf2()
	__ractx._ra4d7743afStep5()
	__ractx._ra4d7743afIf6()
	{
		deferFn := __ractx.v9.Body.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra4d7743afIf9()
	__ractx._ra4d7743afStep13()
	__ractx._ra4d7743afSwitch14()
	__ractx._ra4d7743afIf33()
	__ractx._ra4d7743afIf36()
	{
		__ractx.t4, __ractx.t5 = &Response{Text: __ractx.v11.text.String(),
			Model: __ractx.v11.model, Usage: __ractx.v11.usage, TTFT: __ractx.v11.ttft, ToolCalls: __ractx.v11.toolCalls()}, nil
		panic(_ra4d7743afReturn)
	}
}

var _ra4d7743afReturn = &struct{}{}

type _ra4d7743afLoop struct {
	id        int
	breakLoop bool
}

func _ra4d7743afRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4d7743afRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4d7743afReturn {
		panic(value)
	}
}
func _ra4d7743afRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4d7743afRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4d7743afRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4d7743afLoop)
	if !_ra4d7743afLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4d7743afLoopMatches(signal _ra4d7743afLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4d7743afAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
