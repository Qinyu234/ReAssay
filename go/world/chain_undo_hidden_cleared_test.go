package world

import "testing"

func TestUndoNRollbackKeepsClearedHiddenMarkerCleared(t *testing.T) {
	__ractx := &_ra207e03d4Ctx{v0: t}
	defer func() {
		value := recover()
		_ra207e03d4RecoverReturn(value)
	}()
	defer func() {
		_ra207e03d4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra207e03d4Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     error
	v5     Pair
	v6     error
	v7     Pair
	v8     error
	v9     error
	v10    map[string][]byte
	v11    string
	v12    error
	v13    map[string][]byte
	defers []func()
}

func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Then4() {
	__ractx._ra207e03d4Step5()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4If2() {
	if __ractx._ra207e03d4Cond3() {
		__ractx._ra207e03d4Then4()
	}
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Cond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4IfInit8() {
	__ractx.v4 = __ractx.v1.WriteBytes("p", []byte("P\n"))
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step10() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Then9() {
	__ractx._ra207e03d4Step10()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4If6() {
	__ractx._ra207e03d4IfInit8()
	if __ractx._ra207e03d4Cond7() {
		__ractx._ra207e03d4Then9()
	}
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step11() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "r", "R", "g1")
	__ractx.v5, __ractx.v3 = applyOpPair(__ractx.v1, Op{Kind: KindRm, Path: "p"})
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Cond13() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step15() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Then14() {
	__ractx._ra207e03d4Step15()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4If12() {
	if __ractx._ra207e03d4Cond13() {
		__ractx._ra207e03d4Then14()
	}
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Cond17() bool {
	return __ractx.v6 != nil
}
