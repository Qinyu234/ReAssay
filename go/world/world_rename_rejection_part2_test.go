package world

import "testing"

type _ra93e49adbLoop struct {
	id        int
	breakLoop bool
}

func _ra93e49adbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra93e49adbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra93e49adbReturn {
		panic(value)
	}
}
func _ra93e49adbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra93e49adbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra93e49adbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra93e49adbLoop)
	if !_ra93e49adbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra93e49adbLoopMatches(signal _ra93e49adbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra93e49adbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra93e49adbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestMvRefusesDirectoryTarget(t *testing.T) {
	__ractx := &_raf68e88caCtx{v0: t}
	defer func() {
		value := recover()
		_raf68e88caRecoverReturn(value)
	}()
	defer func() {
		_raf68e88caRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf68e88caCtx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     error
	v5     string
	v6     error
	defers []func()
}

func (__ractx *_raf68e88caCtx) _raf68e88caStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_raf68e88caCtx) _raf68e88caCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raf68e88caCtx) _raf68e88caIfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("a.txt", []byte("a"))
}
func (__ractx *_raf68e88caCtx) _raf68e88caStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raf68e88caCtx) _raf68e88caThen5() {
	__ractx._raf68e88caStep6()
}
