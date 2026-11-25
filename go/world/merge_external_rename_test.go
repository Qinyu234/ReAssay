package world

import "testing"

func TestMergeExternalRenameIsOneMvPair(t *testing.T) {
	__ractx := &_rac39258b6Ctx{v0: t}
	defer func() {
		value := recover()
		_rac39258b6RecoverReturn(value)
	}()
	defer func() {
		_rac39258b6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac39258b6Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     *Snapshot
	v4     error
	v5     error
	v6     *Snapshot
	v7     []Pair
	v8     Op
	v9     Op
	v10    error
	v11    []byte
	v12    bool
	v13    error
	defers []func()
}

func (__ractx *_rac39258b6Ctx) _rac39258b6Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rac39258b6Ctx) _rac39258b6IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("old.txt", []byte("content\n"))
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Then5() {
	__ractx._rac39258b6Step6()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6If2() {
	__ractx._rac39258b6IfInit4()
	if __ractx._rac39258b6Cond3() {
		__ractx._rac39258b6Then5()
	}
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step7() {
	__ractx.v3, __ractx.v4 = __ractx.v1.Capture()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Cond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Then10() {
	__ractx._rac39258b6Step11()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6If8() {
	if __ractx._rac39258b6Cond9() {
		__ractx._rac39258b6Then10()
	}
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Cond13() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rac39258b6Ctx) _rac39258b6IfInit14() {
	__ractx.v5 = __ractx.v1.Rename("old.txt", "new.txt")
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Then15() {
	__ractx._rac39258b6Step16()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6If12() {
	__ractx._rac39258b6IfInit14()
	if __ractx._rac39258b6Cond13() {
		__ractx._rac39258b6Then15()
	}
}
