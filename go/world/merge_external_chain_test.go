package world

import "testing"

func TestMergeExternalSpliceUndoThroughChain(t *testing.T) {
	__ractx := &_rab0520a13Ctx{v0: t}
	defer func() {
		value := recover()
		_rab0520a13RecoverReturn(value)
	}()
	defer func() {
		_rab0520a13RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab0520a13Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     []byte
	v5     error
	v6     *Snapshot
	v7     error
	v8     *Snapshot
	v9     []Pair
	v10    error
	v11    error
	v12    []byte
	v13    []Record
	defers []func()
}

func (__ractx *_rab0520a13Ctx) _rab0520a13Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Then4() {
	__ractx._rab0520a13Step5()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13If2() {
	if __ractx._rab0520a13Cond3() {
		__ractx._rab0520a13Then4()
	}
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step6() {
	__ractx.v4 = []byte("line one\nline two\n")
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Cond8() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rab0520a13Ctx) _rab0520a13IfInit9() {
	__ractx.v5 = __ractx.v1.WriteBytes("code.txt", __ractx.v4)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step11() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Then10() {
	__ractx._rab0520a13Step11()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13If7() {
	__ractx._rab0520a13IfInit9()
	if __ractx._rab0520a13Cond8() {
		__ractx._rab0520a13Then10()
	}
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step12() {
	__ractx.v6, __ractx.v3 = __ractx.v1.Capture()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Cond14() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step16() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Then15() {
	__ractx._rab0520a13Step16()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13If13() {
	if __ractx._rab0520a13Cond14() {
		__ractx._rab0520a13Then15()
	}
}
