package world

import "sync"

func (__ractx *_rae1ec51fCtx) _rae1ec51fFor27() {
	__ractx._rae1ec51fInit28()
	for __ractx._rae1ec51fCond29() {
		if _rae1ec51fRunLoop(2, func() {
			__ractx._rae1ec51fLoop30()
		}) {
			return
		}
		__ractx._rae1ec51fPost38()
	}
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fLoop4() {
	__ractx._rae1ec51fStep5()
	__ractx._rae1ec51fIf6()
	__ractx._rae1ec51fStep10()
	{
		__ractx.v7 = *new(sync.WaitGroup)
	}
	__ractx._rae1ec51fStep11()
	{
		__ractx.v8 = *new(int)
	}
	{
		__ractx.v9 = *new(error)
	}
	__ractx._rae1ec51fStep12()
	__ractx._rae1ec51fStep13()
	__ractx._rae1ec51fStep14()
	__ractx._rae1ec51fIf15()
	__ractx._rae1ec51fIf18()
	__ractx._rae1ec51fStep22()
	__ractx._rae1ec51fIf23()
	__ractx._rae1ec51fFor27()
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fPost39() {
	__ractx.v1++
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fFor1() {
	__ractx._rae1ec51fInit2()
	for __ractx._rae1ec51fCond3() {
		if _rae1ec51fRunLoop(1, func() {
			__ractx._rae1ec51fLoop4()
		}) {
			return
		}
		__ractx._rae1ec51fPost39()
	}
}
func (__ractx *_rae1ec51fCtx) execute() {
	__ractx._rae1ec51fFor1()
}

var _rae1ec51fReturn = &struct{}{}

type _rae1ec51fLoop struct {
	id        int
	breakLoop bool
}

func _rae1ec51fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae1ec51fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae1ec51fReturn {
		panic(value)
	}
}
func _rae1ec51fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae1ec51fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae1ec51fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae1ec51fLoop)
	if !_rae1ec51fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae1ec51fLoopMatches(signal _rae1ec51fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae1ec51fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
