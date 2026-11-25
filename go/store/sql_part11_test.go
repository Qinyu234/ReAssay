package store

import "testing"

func _ra634e7aaeRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra634e7aaeReturn {
		panic(value)
	}
}
func _ra634e7aaeRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra634e7aaeRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra634e7aaeRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra634e7aaeLoop)
	if !_ra634e7aaeLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra634e7aaeLoopMatches(signal _ra634e7aaeLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra634e7aaeAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra634e7aaeAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestAsidesAndLastValues(t *testing.T) {
	__ractx := &_ra4d3697fCtx{v0: t}
	defer func() {
		value := recover()
		_ra4d3697fRecoverReturn(value)
	}()
	defer func() {
		_ra4d3697fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4d3697fCtx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     []TodoItem
	v5     []TodoItem
	v6     error
	v7     *Session
	v8     int64
	v9     []TodoItem
	v10    bool
	v11    []Event
	v12    Event
	defers []func()
	t14    []Event
}

func (__ractx *_ra4d3697fCtx) _ra4d3697fStep1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fStep2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Resume(`/work/a`, "deepseek", "flash")
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fStep6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fThen5() {
	__ractx._ra4d3697fStep6()
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fIf3() {
	if __ractx._ra4d3697fCond4() {
		__ractx._ra4d3697fThen5()
	}
}
