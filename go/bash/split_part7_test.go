package bash

import "testing"

func (__ractx *_raf4eb63adCtx) _raf4eb63adThen14() {
	__ractx._raf4eb63adStep15()
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adIf11() {
	__ractx._raf4eb63adIfInit13()
	if __ractx._raf4eb63adCond12() {
		__ractx._raf4eb63adThen14()
	}
}
func (__ractx *_raf4eb63adCtx) execute() {
	__ractx._raf4eb63adStep1()
	__ractx._raf4eb63adIf2()
	__ractx._raf4eb63adStep6()
	__ractx._raf4eb63adIf7()
	__ractx._raf4eb63adIf11()
}

var _raf4eb63adReturn = &struct{}{}

type _raf4eb63adLoop struct {
	id        int
	breakLoop bool
}

func _raf4eb63adRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf4eb63adRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf4eb63adReturn {
		panic(value)
	}
}
func _raf4eb63adRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf4eb63adRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf4eb63adRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf4eb63adLoop)
	if !_raf4eb63adLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf4eb63adLoopMatches(signal _raf4eb63adLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf4eb63adAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf4eb63adAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestFreeShellOutsideQuotesIsRejected(t *testing.T) {
	__ractx := &_ra83a6670eCtx{v0: t}
	defer func() {
		value := recover()
		_ra83a6670eRecoverReturn(value)
	}()
	defer func() {
		_ra83a6670eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra83a6670eCtx struct {
	v0     *testing.T
	v1     string
	v2     error
	v3     string
	v4     error
	defers []func()
	t6     []string
	t7     []string
}

func (__ractx *_ra83a6670eCtx) _ra83a6670eRangeValue2() {
	__ractx.t6 = []string{"echo $(x)", "echo `x`", "a & b", "echo a&b", "echo a &"}
}
