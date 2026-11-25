package world

import "testing"

func TestSedRestoreIsContentAnchored(t *testing.T) {
	__ractx := &_rab3fc3f44Ctx{v0: t}
	defer func() {
		value := recover()
		_rab3fc3f44RecoverReturn(value)
	}()
	defer func() {
		_rab3fc3f44RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab3fc3f44Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     Op
	v4     Op
	v5     error
	v6     error
	v7     error
	v8     error
	v9     string
	v10    string
	defers []func()
}

func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("a.txt", []byte("a\nb\nc\n"))
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Then5() {
	__ractx._rab3fc3f44Step6()
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44If2() {
	__ractx._rab3fc3f44IfInit4()
	if __ractx._rab3fc3f44Cond3() {
		__ractx._rab3fc3f44Then5()
	}
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Step7() {
	__ractx.v3 = Op{Kind: KindSedSubst, Path: "a.txt", From: 2, To: 2, Content: []byte("X\n")}
	__ractx.v4, __ractx.v5 = __ractx.v3.Inverse(__ractx.v1)
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Step11() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Then10() {
	__ractx._rab3fc3f44Step11()
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44If8() {
	if __ractx._rab3fc3f44Cond9() {
		__ractx._rab3fc3f44Then10()
	}
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Cond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44IfInit14() {
	__ractx.v6 = __ractx.v3.Apply(__ractx.v1)
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Step16() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Then15() {
	__ractx._rab3fc3f44Step16()
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44If12() {
	__ractx._rab3fc3f44IfInit14()
	if __ractx._rab3fc3f44Cond13() {
		__ractx._rab3fc3f44Then15()
	}
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Cond18() bool {
	return __ractx.v7 != nil
}
