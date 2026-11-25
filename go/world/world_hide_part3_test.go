package world

import "testing"

func _ra9219022fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9219022fReturn {
		panic(value)
	}
}
func _ra9219022fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9219022fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9219022fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9219022fLoop)
	if !_ra9219022fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9219022fLoopMatches(signal _ra9219022fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9219022fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9219022fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestHideLeavesDirectoryEmpty(t *testing.T) {
	__ractx := &_ra26e5d688Ctx{v0: t}
	defer func() {
		value := recover()
		_ra26e5d688RecoverReturn(value)
	}()
	defer func() {
		_ra26e5d688RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra26e5d688Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     error
	defers []func()
}

func (__ractx *_ra26e5d688Ctx) _ra26e5d688Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("d/f.txt", []byte("x"))
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688Then5() {
	__ractx._ra26e5d688Step6()
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688If2() {
	__ractx._ra26e5d688IfInit4()
	if __ractx._ra26e5d688Cond3() {
		__ractx._ra26e5d688Then5()
	}
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688IfInit9() {
	__ractx.v3 = __ractx.v1.Hide("d/f.txt")
}
