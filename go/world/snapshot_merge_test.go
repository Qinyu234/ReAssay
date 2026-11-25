package world

import "testing"

func TestMergeExternalRoundTrip(t *testing.T) {
	__ractx := &_rad40ee158Ctx{v0: t}
	defer func() {
		value := recover()
		_rad40ee158RecoverReturn(value)
	}()
	defer func() {
		_rad40ee158RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad40ee158Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     error
	v5     *Snapshot
	v6     error
	v7     error
	v8     error
	v9     error
	v10    *Snapshot
	v11    []Pair
	v12    int
	v13    error
	v14    []string
	v15    []string
	defers []func()
}

func (__ractx *_rad40ee158Ctx) _rad40ee158Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rad40ee158Ctx) _rad40ee158IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("keep.txt", []byte("keep"))
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Then5() {
	__ractx._rad40ee158Step6()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158If2() {
	__ractx._rad40ee158IfInit4()
	if __ractx._rad40ee158Cond3() {
		__ractx._rad40ee158Then5()
	}
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rad40ee158Ctx) _rad40ee158IfInit9() {
	__ractx.v3 = __ractx.v1.WriteBytes("edit.txt", []byte("old"))
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Then10() {
	__ractx._rad40ee158Step11()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158If7() {
	__ractx._rad40ee158IfInit9()
	if __ractx._rad40ee158Cond8() {
		__ractx._rad40ee158Then10()
	}
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond13() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rad40ee158Ctx) _rad40ee158IfInit14() {
	__ractx.v4 = __ractx.v1.WriteBytes("gone.txt", []byte("gone"))
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step16() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Then15() {
	__ractx._rad40ee158Step16()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158If12() {
	__ractx._rad40ee158IfInit14()
	if __ractx._rad40ee158Cond13() {
		__ractx._rad40ee158Then15()
	}
}
