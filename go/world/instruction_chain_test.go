package world

import "testing"

func TestChainAppendAndUndo(t *testing.T) {
	__ractx := &_rae49e0503Ctx{v0: t}
	defer func() {
		value := recover()
		_rae49e0503RecoverReturn(value)
	}()
	defer func() {
		_rae49e0503RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae49e0503Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     error
	v5     Op
	v6     Op
	v7     error
	v8     Record
	v9     error
	v10    string
	v11    []Record
	defers []func()
}

func (__ractx *_rae49e0503Ctx) _rae49e0503Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Then4() {
	__ractx._rae49e0503Step5()
}
func (__ractx *_rae49e0503Ctx) _rae49e0503If2() {
	if __ractx._rae49e0503Cond3() {
		__ractx._rae49e0503Then4()
	}
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Cond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rae49e0503Ctx) _rae49e0503IfInit8() {
	__ractx.v4 = __ractx.v1.WriteBytes("a.txt", []byte("old\n"))
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step10() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Then9() {
	__ractx._rae49e0503Step10()
}
func (__ractx *_rae49e0503Ctx) _rae49e0503If6() {
	__ractx._rae49e0503IfInit8()
	if __ractx._rae49e0503Cond7() {
		__ractx._rae49e0503Then9()
	}
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step11() {
	__ractx.v5 = Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("new\n")}
	__ractx.v6, __ractx.v3 = __ractx.v5.Inverse(__ractx.v1)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Cond13() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step15() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Then14() {
	__ractx._rae49e0503Step15()
}
func (__ractx *_rae49e0503Ctx) _rae49e0503If12() {
	if __ractx._rae49e0503Cond13() {
		__ractx._rae49e0503Then14()
	}
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Cond17() bool {
	return __ractx.v7 != nil
}
