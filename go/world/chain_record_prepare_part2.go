package world

import (
	"fmt"
	"time"
)

func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1IfInit15() {
	__ractx.v13 = Checkpoint(__ractx.v10)
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Then16() {
	{
		__ractx.t8, __ractx.t9 = Record{}, __ractx.v13
		panic(_ra6a1ba2f1Return)
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1If13() {
	__ractx._ra6a1ba2f1IfInit15()
	if __ractx._ra6a1ba2f1Cond14() {
		__ractx._ra6a1ba2f1Then16()
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Step17() {
	__ractx.v14, __ractx.v15 = __ractx.v0.records(true)
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Cond19() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Then20() {
	{
		__ractx.t8, __ractx.t9 = Record{}, __ractx.v15
		panic(_ra6a1ba2f1Return)
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1If18() {
	if __ractx._ra6a1ba2f1Cond19() {
		__ractx._ra6a1ba2f1Then20()
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Cond22() bool {
	return __ractx.v16 != nil
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1IfInit23() {
	__ractx.v16 = verifyRecords(__ractx.v14)
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Then24() {
	{
		__ractx.t8, __ractx.t9 = Record{},
			fmt.Errorf("refusing to append to a chain that fails verification: %w", __ractx.v16)
		panic(_ra6a1ba2f1Return)
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1If21() {
	__ractx._ra6a1ba2f1IfInit23()
	if __ractx._ra6a1ba2f1Cond22() {
		__ractx._ra6a1ba2f1Then24()
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Step25() {
	__ractx.v17 = ""
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Cond27() bool {
	return len(__ractx.v14) > 0
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Step29() {
	__ractx.v17 = __ractx.v14[len(__ractx.v14)-1].Hash
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Then28() {
	__ractx._ra6a1ba2f1Step29()
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1If26() {
	if __ractx._ra6a1ba2f1Cond27() {
		__ractx._ra6a1ba2f1Then28()
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Step30() {
	__ractx.v18 = Record{Seq: int64(len(__ractx.v14)) + 1,
		At: time.Now(), Cmd: __ractx.v1, Pairs: __ractx.v7,
		Group: __ractx.v3, Stage: __ractx.v4, Call: __ractx.v2,
		Kind: __ractx.v5, Actor: __ractx.v6.Actor, Owner: __ractx.v6.Owner,
		Stamp: __ractx.v6.Stamp, Prev: __ractx.v17, TraceID: __ractx.v6.TraceID, SpanID: __ractx.v6.SpanID}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Cond32() bool {
	return __ractx.v5 == KindUndo && __ractx.v18.Group == ""
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Step34() {
	__ractx.v18.Group = fmt.Sprintf("undo@%d", __ractx.v18.Seq)
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Then33() {
	__ractx._ra6a1ba2f1Step34()
}
