package llm

import (
	"fmt"
	"strings"
)

func (__ractx *_ra8ae708adCtx) _ra8ae708adRange5() {
	__ractx._ra8ae708adRangeValue6()
	for _, __ractx.v6 = range __ractx.t8 {
		if _ra8ae708adRunLoop(1, func() {
			__ractx._ra8ae708adLoop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra8ae708adCtx) _ra8ae708adCond13() bool {
	return __ractx.v5.Len() == 0
}
func (__ractx *_ra8ae708adCtx) _ra8ae708adThen14() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("response has no text block: %s", snippet(__ractx.v0))
		panic(_ra8ae708adReturn)
	}
}
func (__ractx *_ra8ae708adCtx) _ra8ae708adIf12() {
	if __ractx._ra8ae708adCond13() {
		__ractx._ra8ae708adThen14()
	}
}
func (__ractx *_ra8ae708adCtx) execute() {
	{
		__ractx.v3 = *new(anthropicReply)
	}
	__ractx._ra8ae708adIf1()
	{
		__ractx.v5 = *new(strings.Builder)
	}
	__ractx._ra8ae708adRange5()
	__ractx._ra8ae708adIf12()
	{
		__ractx.t1, __ractx.t2 = &Response{Text: __ractx.v5.String(),
			Model: __ractx.v3.Model, Usage: mergeAnthropic(Usage{}, __ractx.v3.Usage)}, nil
		panic(_ra8ae708adReturn)
	}
}

var _ra8ae708adReturn = &struct{}{}

type _ra8ae708adLoop struct {
	id        int
	breakLoop bool
}

func _ra8ae708adRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8ae708adRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8ae708adReturn {
		panic(value)
	}
}
func _ra8ae708adRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8ae708adRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8ae708adRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8ae708adLoop)
	if !_ra8ae708adLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8ae708adLoopMatches(signal _ra8ae708adLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8ae708adAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8ae708adAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
