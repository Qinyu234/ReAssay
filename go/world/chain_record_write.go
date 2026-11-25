package world

import (
	"encoding/json"
	"os"
)

func (c *Chain) appendRecordLocked(cmd, call, group string,
	stage int, kind string, meta RecordMeta, pairs []Pair) (result1 Record, result2 error) {
	__ractx := &_ra527a0139Ctx{v0: c, v1: cmd, v2: call, v3: group, v4: stage, v5: kind, v6: meta, v7: pairs}
	defer func() {
		value := recover()
		result1 = __ractx.t8
		result2 = __ractx.t9
		_ra527a0139RecoverReturn(value)
	}()
	defer func() {
		_ra527a0139RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra527a0139Ctx struct {
	v0     *Chain
	v1     string
	v2     string
	v3     string
	v4     int
	v5     string
	v6     RecordMeta
	v7     []Pair
	t8     Record
	t9     error
	v10    Record
	v11    error
	v12    []byte
	v13    *os.File
	v14    error
	v15    error
	defers []func()
}

func (__ractx *_ra527a0139Ctx) _ra527a0139Step1() {
	__ractx.v10, __ractx.v11 = __ractx.v0.prepareRecordLocked(__ractx.v1,
		__ractx.v2, __ractx.v3, __ractx.v4, __ractx.v5, __ractx.v6, __ractx.v7)
}
func (__ractx *_ra527a0139Ctx) _ra527a0139Cond3() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra527a0139Ctx) _ra527a0139Then4() {
	{
		__ractx.t8, __ractx.t9 = Record{}, __ractx.v11
		panic(_ra527a0139Return)
	}
}
func (__ractx *_ra527a0139Ctx) _ra527a0139If2() {
	if __ractx._ra527a0139Cond3() {
		__ractx._ra527a0139Then4()
	}
}
func (__ractx *_ra527a0139Ctx) _ra527a0139Step5() {
	__ractx.v12, __ractx.v11 = json.Marshal(__ractx.v10)
}
func (__ractx *_ra527a0139Ctx) _ra527a0139Cond7() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra527a0139Ctx) _ra527a0139Then8() {
	{
		__ractx.t8, __ractx.t9 = Record{}, __ractx.v11
		panic(_ra527a0139Return)
	}
}
func (__ractx *_ra527a0139Ctx) _ra527a0139If6() {
	if __ractx._ra527a0139Cond7() {
		__ractx._ra527a0139Then8()
	}
}
func (__ractx *_ra527a0139Ctx) _ra527a0139Step9() {
	__ractx.v13, __ractx.v11 = os.OpenFile(__ractx.v0.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
}
func (__ractx *_ra527a0139Ctx) _ra527a0139Cond11() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra527a0139Ctx) _ra527a0139Then12() {
	{
		__ractx.t8, __ractx.t9 = Record{}, __ractx.v11
		panic(_ra527a0139Return)
	}
}
func (__ractx *_ra527a0139Ctx) _ra527a0139If10() {
	if __ractx._ra527a0139Cond11() {
		__ractx._ra527a0139Then12()
	}
}
func (__ractx *_ra527a0139Ctx) _ra527a0139Cond14() bool {
	return __ractx.v14 != nil
}
func (__ractx *_ra527a0139Ctx) _ra527a0139IfInit15() {
	_, __ractx.v14 = __ractx.v13.Write(append(__ractx.v12, '\n'))
}
