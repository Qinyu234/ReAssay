package world

import (
	"errors"
	"testing"
)

func TestUndoRollsBackWorldWhenAppendFails(t *testing.T) {
	__ractx := &_ra5084949bCtx{v0: t}
	defer func() {
		value := recover()
		_ra5084949bRecoverReturn(value)
	}()
	defer func() {
		_ra5084949bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra5084949bCtx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     error
	v5     string
	v6     []Record
	defers []func()
}

func (__ractx *_ra5084949bCtx) _ra5084949bStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra5084949bCtx) _ra5084949bCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra5084949bCtx) _ra5084949bStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra5084949bCtx) _ra5084949bThen4() {
	__ractx._ra5084949bStep5()
}
func (__ractx *_ra5084949bCtx) _ra5084949bIf2() {
	if __ractx._ra5084949bCond3() {
		__ractx._ra5084949bThen4()
	}
}
func (__ractx *_ra5084949bCtx) _ra5084949bStep6() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "a.txt", "old", "g1")
	__ractx.v2.appendFailure = errors.New("disk full")
}
func (__ractx *_ra5084949bCtx) _ra5084949bCond8() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra5084949bCtx) _ra5084949bIfInit9() {
	_, __ractx.v4 = __ractx.v2.UndoN(__ractx.v1, 1)
}
func (__ractx *_ra5084949bCtx) _ra5084949bStep11() {
	__ractx.v0.Fatal("the chain append failed but the undo reported success")
}
func (__ractx *_ra5084949bCtx) _ra5084949bThen10() {
	__ractx._ra5084949bStep11()
}
func (__ractx *_ra5084949bCtx) _ra5084949bIf7() {
	__ractx._ra5084949bIfInit9()
	if __ractx._ra5084949bCond8() {
		__ractx._ra5084949bThen10()
	}
}
func (__ractx *_ra5084949bCtx) _ra5084949bStep12() {
	__ractx.v5, __ractx.v3 = __ractx.v1.Read("a.txt")
}
func (__ractx *_ra5084949bCtx) _ra5084949bCond14() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra5084949bCtx) _ra5084949bStep16() {
	__ractx.v0.Fatalf("a.txt is gone after rollback: %v", __ractx.v3)
}
func (__ractx *_ra5084949bCtx) _ra5084949bThen15() {
	__ractx._ra5084949bStep16()
}
func (__ractx *_ra5084949bCtx) _ra5084949bIf13() {
	if __ractx._ra5084949bCond14() {
		__ractx._ra5084949bThen15()
	}
}
func (__ractx *_ra5084949bCtx) _ra5084949bCond18() bool {
	return __ractx.v5 != "old"
}
