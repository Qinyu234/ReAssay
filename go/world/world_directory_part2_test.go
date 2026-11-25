package world

import "testing"

type _ra5fc16d0eLoop struct {
	id        int
	breakLoop bool
}

func _ra5fc16d0eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5fc16d0eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5fc16d0eReturn {
		panic(value)
	}
}
func _ra5fc16d0eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5fc16d0eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5fc16d0eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5fc16d0eLoop)
	if !_ra5fc16d0eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5fc16d0eLoopMatches(signal _ra5fc16d0eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5fc16d0eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5fc16d0eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRenameNeedsExistingParent(t *testing.T) {
	__ractx := &_raf45a6894Ctx{v0: t}
	defer func() {
		value := recover()
		_raf45a6894RecoverReturn(value)
	}()
	defer func() {
		_raf45a6894RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf45a6894Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     bool
	v5     string
	v6     error
	v7     error
	v8     error
	v9     string
	v10    error
	defers []func()
}

func (__ractx *_raf45a6894Ctx) _raf45a6894Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raf45a6894Ctx) _raf45a6894IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("src", []byte("x"))
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Then5() {
	__ractx._raf45a6894Step6()
}
