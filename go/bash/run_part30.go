package bash

import (
	"sort"
	"strings"
)

func (__ractx *_raee23e28fCtx) _raee23e28fRange15() {
	__ractx._raee23e28fRangeValue16()
	for _, __ractx.v11 = range __ractx.t15 {
		if _raee23e28fRunLoop(1, func() {
			__ractx._raee23e28fLoop17()
		}) {
			return
		}
	}
}
func (__ractx *_raee23e28fCtx) _raee23e28fStep35() {
	sort.Strings(__ractx.v10)
}
func (__ractx *_raee23e28fCtx) _raee23e28fCond37() bool {
	return len(__ractx.v10) == 0
}
func (__ractx *_raee23e28fCtx) _raee23e28fThen38() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = "", nil, nil
		panic(_raee23e28fReturn)
	}
}
func (__ractx *_raee23e28fCtx) _raee23e28fIf36() {
	if __ractx._raee23e28fCond37() {
		__ractx._raee23e28fThen38()
	}
}
func (__ractx *_raee23e28fCtx) execute() {
	__ractx._raee23e28fStep1()
	__ractx._raee23e28fIf2()
	__ractx._raee23e28fStep5()
	__ractx._raee23e28fIf6()
	__ractx._raee23e28fStep10()
	__ractx._raee23e28fIf11()
	{
		__ractx.v10 = *new([]string)
	}
	__ractx._raee23e28fRange15()
	__ractx._raee23e28fStep35()
	__ractx._raee23e28fIf36()
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = strings.Join(__ractx.v10, "\n")+"\n", nil, nil
		panic(_raee23e28fReturn)
	}
}

var _raee23e28fReturn = &struct{}{}

type _raee23e28fLoop struct {
	id        int
	breakLoop bool
}

func _raee23e28fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raee23e28fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raee23e28fReturn {
		panic(value)
	}
}
func _raee23e28fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raee23e28fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raee23e28fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raee23e28fLoop)
	if !_raee23e28fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raee23e28fLoopMatches(signal _raee23e28fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raee23e28fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
