package world

import "testing"

func TestReadWriteRoundTrip(t *testing.T) {
	__ractx := &_raefcfdeb8Ctx{v0: t}
	defer func() {
		value := recover()
		_raefcfdeb8RecoverReturn(value)
	}()
	defer func() {
		_raefcfdeb8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raefcfdeb8Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     string
	v4     error
	v5     []string
	v6     []string
	defers []func()
}

func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("a/b.txt", []byte("hello"))
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Step6() {
	__ractx.v0.Fatalf("write: %v", __ractx.v2)
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Then5() {
	__ractx._raefcfdeb8Step6()
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8If2() {
	__ractx._raefcfdeb8IfInit4()
	if __ractx._raefcfdeb8Cond3() {
		__ractx._raefcfdeb8Then5()
	}
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Step7() {
	__ractx.v3, __ractx.v4 = __ractx.v1.Read("a/b.txt")
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Cond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Step11() {
	__ractx.v0.Fatalf("read: %v", __ractx.v4)
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Then10() {
	__ractx._raefcfdeb8Step11()
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8If8() {
	if __ractx._raefcfdeb8Cond9() {
		__ractx._raefcfdeb8Then10()
	}
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Cond13() bool {
	return __ractx.v3 != "hello"
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Step15() {
	__ractx.v0.Fatalf("read = %q", __ractx.v3)
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Then14() {
	__ractx._raefcfdeb8Step15()
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8If12() {
	if __ractx._raefcfdeb8Cond13() {
		__ractx._raefcfdeb8Then14()
	}
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Step16() {
	__ractx.v5, __ractx.v4 = __ractx.v1.List()
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Cond18() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Step20() {
	__ractx.v0.Fatalf("list: %v", __ractx.v4)
}
