package world

import "testing"

func TestUndoRefusesTamperedPreImage(t *testing.T) {
	__ractx := &_ra8ded9c77Ctx{v0: t}
	defer func() {
		value := recover()
		_ra8ded9c77RecoverReturn(value)
	}()
	defer func() {
		_ra8ded9c77RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8ded9c77Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     Op
	v4     Op
	v5     error
	v6     error
	v7     error
	v8     string
	v9     error
	v10    error
	v11    []byte
	defers []func()
}

func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("p", []byte("original\n"))
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Then5() {
	__ractx._ra8ded9c77Step6()
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77If2() {
	__ractx._ra8ded9c77IfInit4()
	if __ractx._ra8ded9c77Cond3() {
		__ractx._ra8ded9c77Then5()
	}
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Step7() {
	__ractx.v3 = Op{Kind: KindRm, Path: "p"}
	__ractx.v4, __ractx.v5 = __ractx.v3.Inverse(__ractx.v1)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Step11() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Then10() {
	__ractx._ra8ded9c77Step11()
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77If8() {
	if __ractx._ra8ded9c77Cond9() {
		__ractx._ra8ded9c77Then10()
	}
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Cond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77IfInit14() {
	__ractx.v6 = __ractx.v3.Apply(__ractx.v1)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Step16() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Then15() {
	__ractx._ra8ded9c77Step16()
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77If12() {
	__ractx._ra8ded9c77IfInit14()
	if __ractx._ra8ded9c77Cond13() {
		__ractx._ra8ded9c77Then15()
	}
}
