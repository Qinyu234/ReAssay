package modelserver_test

import "reassay/modelserver"

func (__ractx *_radc1cb55aCtx) execute() {
	__ractx._radc1cb55aStep1()
	{
		deferFn := __ractx.v0.mu.Unlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._radc1cb55aStep2()
	__ractx._radc1cb55aStep3()
	__ractx._radc1cb55aStep4()
	__ractx._radc1cb55aIf5()
	__ractx._radc1cb55aStep9()
	__ractx._radc1cb55aStep10()
	__ractx._radc1cb55aStep11()
	__ractx._radc1cb55aStep12()
	__ractx._radc1cb55aStep13()
	__ractx._radc1cb55aIf14()
	__ractx._radc1cb55aStep19()
	__ractx._radc1cb55aRange20()
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = __ractx.v6, __ractx.v0.block, __ractx.v6 <= __ractx.v0.failFirst
		panic(_radc1cb55aReturn)
	}
}

var _radc1cb55aReturn = &struct{}{}

type _radc1cb55aLoop struct {
	id        int
	breakLoop bool
}

func _radc1cb55aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _radc1cb55aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _radc1cb55aReturn {
		panic(value)
	}
}
func _radc1cb55aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _radc1cb55aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _radc1cb55aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_radc1cb55aLoop)
	if !_radc1cb55aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _radc1cb55aLoopMatches(signal _radc1cb55aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _radc1cb55aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _radc1cb55aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (v *fakeVendor) finishHit() {
	v.mu.Lock()
	v.concurrent--
	v.mu.Unlock()
}
func (v *fakeVendor) snapshot() (string, *modelserver.ToolCall) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.text, v.tool
}
