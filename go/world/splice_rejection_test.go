package world

import "testing"

func TestSpliceRejectsOutOfBounds(t *testing.T) {
	__ractx := &_rae4d8fd46Ctx{v0: t}
	defer func() {
		value := recover()
		_rae4d8fd46RecoverReturn(value)
	}()
	defer func() {
		_rae4d8fd46RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae4d8fd46Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     Op
	v4     error
	v5     []byte
	v6     error
	defers []func()
	t8     []Op
}

func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("p", []byte("abc"))
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Then5() {
	__ractx._rae4d8fd46Step6()
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46If2() {
	__ractx._rae4d8fd46IfInit4()
	if __ractx._rae4d8fd46Cond3() {
		__ractx._rae4d8fd46Then5()
	}
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46RangeValue8() {
	__ractx.t8 = []Op{{Kind: KindSplice, Path: "p", Off: 2, Drop: 2}, {Kind: KindSplice, Path: "p", Off: 4}}
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Cond11() bool {
	return __ractx.v4 == nil
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46IfInit12() {
	__ractx.v4 = __ractx.v3.Apply(__ractx.v1)
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Step14() {
	__ractx.v0.Fatalf("%+v succeeded despite being out of bounds", __ractx.v3)
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Then13() {
	__ractx._rae4d8fd46Step14()
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46If10() {
	__ractx._rae4d8fd46IfInit12()
	if __ractx._rae4d8fd46Cond11() {
		__ractx._rae4d8fd46Then13()
	}
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Loop9() {
	__ractx._rae4d8fd46If10()
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Range7() {
	__ractx._rae4d8fd46RangeValue8()
	for _, __ractx.v3 = range __ractx.t8 {
		if _rae4d8fd46RunLoop(1, func() {
			__ractx._rae4d8fd46Loop9()
		}) {
			return
		}
	}
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Step15() {
	__ractx.v5, __ractx.v6 = __ractx.v1.ReadBytes("p")
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Cond17() bool {
	return __ractx.v6 != nil
}
