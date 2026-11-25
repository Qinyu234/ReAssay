package bash

import "testing"

var _rafbcc27ddReturn = &struct{}{}

type _rafbcc27ddLoop struct {
	id        int
	breakLoop bool
}

func _rafbcc27ddRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafbcc27ddRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafbcc27ddReturn {
		panic(value)
	}
}
func _rafbcc27ddRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafbcc27ddRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafbcc27ddRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafbcc27ddLoop)
	if !_rafbcc27ddLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafbcc27ddLoopMatches(signal _rafbcc27ddLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafbcc27ddAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafbcc27ddAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestEmptyLineAndCollapsedSeparators(t *testing.T) {
	__ractx := &_rae150cf90Ctx{v0: t}
	defer func() {
		value := recover()
		_rae150cf90RecoverReturn(value)
	}()
	defer func() {
		_rae150cf90RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae150cf90Ctx struct {
	v0     *testing.T
	v1     []Token
	v2     error
	v3     []Token
	v4     error
	v5     []string
	v6     []string
	defers []func()
}

func (__ractx *_rae150cf90Ctx) _rae150cf90Cond2() bool {
	return __ractx.v2 != nil || len(__ractx.v1) != 0
}
func (__ractx *_rae150cf90Ctx) _rae150cf90IfInit3() {
	__ractx.v1, __ractx.v2 = Split("")
}
func (__ractx *_rae150cf90Ctx) _rae150cf90Step5() {
	__ractx.v0.Fatalf("empty line: %v %v", __ractx.v1, __ractx.v2)
}
func (__ractx *_rae150cf90Ctx) _rae150cf90Then4() {
	__ractx._rae150cf90Step5()
}
