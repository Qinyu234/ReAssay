package world

import "testing"

func TestUndoNRollbackRestoresHiddenMarker(t *testing.T) {
	__ractx := &_raadd23c61Ctx{v0: t}
	defer func() {
		value := recover()
		_raadd23c61RecoverReturn(value)
	}()
	defer func() {
		_raadd23c61RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raadd23c61Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     error
	v5     Pair
	v6     error
	v7     error
	v8     map[string][]byte
	v9     string
	v10    []byte
	v11    error
	v12    map[string][]byte
	defers []func()
}

func (__ractx *_raadd23c61Ctx) _raadd23c61Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Then4() {
	__ractx._raadd23c61Step5()
}
func (__ractx *_raadd23c61Ctx) _raadd23c61If2() {
	if __ractx._raadd23c61Cond3() {
		__ractx._raadd23c61Then4()
	}
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Cond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raadd23c61Ctx) _raadd23c61IfInit8() {
	__ractx.v4 = __ractx.v1.WriteBytes("p", []byte("P\n"))
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step10() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Then9() {
	__ractx._raadd23c61Step10()
}
func (__ractx *_raadd23c61Ctx) _raadd23c61If6() {
	__ractx._raadd23c61IfInit8()
	if __ractx._raadd23c61Cond7() {
		__ractx._raadd23c61Then9()
	}
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step11() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "r", "R", "g1")
	__ractx.v5, __ractx.v3 = applyOpPair(__ractx.v1, Op{Kind: KindRm, Path: "p"})
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Cond13() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step15() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Then14() {
	__ractx._raadd23c61Step15()
}
func (__ractx *_raadd23c61Ctx) _raadd23c61If12() {
	if __ractx._raadd23c61Cond13() {
		__ractx._raadd23c61Then14()
	}
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Cond17() bool {
	return __ractx.v6 != nil
}
