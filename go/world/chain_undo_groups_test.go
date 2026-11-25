package world

import "testing"

func TestUndoRecordsGetDistinctGroupsAndEmptyGroupIsRefused(t *testing.T) {
	__ractx := &_ra4067e956Ctx{v0: t}
	defer func() {
		value := recover()
		_ra4067e956RecoverReturn(value)
	}()
	defer func() {
		_ra4067e956RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4067e956Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     error
	v5     error
	v6     []Record
	v7     Record
	v8     Record
	v9     int
	v10    error
	v11    []Record
	defers []func()
}

func (__ractx *_ra4067e956Ctx) _ra4067e956Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Then4() {
	__ractx._ra4067e956Step5()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956If2() {
	if __ractx._ra4067e956Cond3() {
		__ractx._ra4067e956Then4()
	}
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step6() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "a.txt", "a", "g1")
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "b.txt", "b", "g1")
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Cond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra4067e956Ctx) _ra4067e956IfInit9() {
	_, __ractx.v4 = __ractx.v2.UndoN(__ractx.v1, 1)
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Then10() {
	__ractx._ra4067e956Step11()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956If7() {
	__ractx._ra4067e956IfInit9()
	if __ractx._ra4067e956Cond8() {
		__ractx._ra4067e956Then10()
	}
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Cond13() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra4067e956Ctx) _ra4067e956IfInit14() {
	_, __ractx.v5 = __ractx.v2.UndoN(__ractx.v1, 1)
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Then15() {
	__ractx._ra4067e956Step16()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956If12() {
	__ractx._ra4067e956IfInit14()
	if __ractx._ra4067e956Cond13() {
		__ractx._ra4067e956Then15()
	}
}
