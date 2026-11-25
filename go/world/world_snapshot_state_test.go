package world

import "testing"

func TestSnapshotIsTheWholeVisibleWorld(t *testing.T) {
	__ractx := &_raf76339f2Ctx{v0: t}
	defer func() {
		value := recover()
		_raf76339f2RecoverReturn(value)
	}()
	defer func() {
		_raf76339f2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf76339f2Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     map[string][]byte
	v5     error
	defers []func()
}

func (__ractx *_raf76339f2Ctx) _raf76339f2Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raf76339f2Ctx) _raf76339f2IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("z.bin", []byte{1, 2})
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Then5() {
	__ractx._raf76339f2Step6()
}
func (__ractx *_raf76339f2Ctx) _raf76339f2If2() {
	__ractx._raf76339f2IfInit4()
	if __ractx._raf76339f2Cond3() {
		__ractx._raf76339f2Then5()
	}
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raf76339f2Ctx) _raf76339f2IfInit9() {
	__ractx.v3 = __ractx.v1.WriteBytes("a/b.txt", []byte("hello"))
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Then10() {
	__ractx._raf76339f2Step11()
}
func (__ractx *_raf76339f2Ctx) _raf76339f2If7() {
	__ractx._raf76339f2IfInit9()
	if __ractx._raf76339f2Cond8() {
		__ractx._raf76339f2Then10()
	}
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Step12() {
	__ractx.v4, __ractx.v5 = __ractx.v1.snapshot()
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Cond14() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Then15() {
	__ractx._raf76339f2Step16()
}
func (__ractx *_raf76339f2Ctx) _raf76339f2If13() {
	if __ractx._raf76339f2Cond14() {
		__ractx._raf76339f2Then15()
	}
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Cond18() bool {
	return len(__ractx.v4) != 2
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Step20() {
	__ractx.v0.Fatalf("snapshot = %v", __ractx.v4)
}
