package world

import "testing"

func TestUndoRecordCarriesMeta(t *testing.T) {
	__ractx := &_ra87485b98Ctx{v0: t}
	defer func() {
		value := recover()
		_ra87485b98RecoverReturn(value)
	}()
	defer func() {
		_ra87485b98RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra87485b98Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     RecordMeta
	v5     error
	v6     []Record
	v7     Record
	defers []func()
}

func (__ractx *_ra87485b98Ctx) _ra87485b98Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Then4() {
	__ractx._ra87485b98Step5()
}
func (__ractx *_ra87485b98Ctx) _ra87485b98If2() {
	if __ractx._ra87485b98Cond3() {
		__ractx._ra87485b98Then4()
	}
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Step6() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "a.txt", "old", "g1")
	__ractx.v4 = RecordMeta{Actor: "model", TraceID: "trace-1", SpanID: "span-1"}
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Cond8() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra87485b98Ctx) _ra87485b98IfInit9() {
	_, __ractx.v5 = __ractx.v2.UndoNMeta(__ractx.v1, 1, __ractx.v4)
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Step11() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Then10() {
	__ractx._ra87485b98Step11()
}
func (__ractx *_ra87485b98Ctx) _ra87485b98If7() {
	__ractx._ra87485b98IfInit9()
	if __ractx._ra87485b98Cond8() {
		__ractx._ra87485b98Then10()
	}
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Step12() {
	__ractx.v6, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Cond14() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Step16() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Then15() {
	__ractx._ra87485b98Step16()
}
func (__ractx *_ra87485b98Ctx) _ra87485b98If13() {
	if __ractx._ra87485b98Cond14() {
		__ractx._ra87485b98Then15()
	}
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Step17() {
	__ractx.v7 = __ractx.v6[len(__ractx.v6)-1]
}
