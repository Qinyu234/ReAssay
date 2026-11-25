package store

import "encoding/json"

func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then37() {
	{
		__ractx.t3 = ErrKilled
		panic(_ra5c93bbf3Return)
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If35() {
	if __ractx._ra5c93bbf3Cond36() {
		__ractx._ra5c93bbf3Then37()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond39() bool {
	return __ractx.v17 != nil
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3IfInit40() {
	__ractx.v17 = __ractx.v9.QueryRowContext(__ractx.v8,
		__ractx.v0.q(sqlSelectNextSeq), __ractx.v1.ID()).Scan(&__ractx.v16)
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then41() {
	{
		__ractx.t3 = __ractx.v17
		panic(_ra5c93bbf3Return)
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If38() {
	__ractx._ra5c93bbf3IfInit40()
	if __ractx._ra5c93bbf3Cond39() {
		__ractx._ra5c93bbf3Then41()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3RangeValue43() {
	__ractx.t28 = __ractx.v5
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step45() {
	__ractx.v5[__ractx.v18].Seq = __ractx.v16 + int64(__ractx.v18)
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step46() {
	__ractx.v19, __ractx.v20 = json.Marshal(__ractx.v5[__ractx.v18])
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond48() bool {
	return __ractx.v20 != nil
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then49() {
	{
		__ractx.t3 = __ractx.v20
		panic(_ra5c93bbf3Return)
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If47() {
	if __ractx._ra5c93bbf3Cond48() {
		__ractx._ra5c93bbf3Then49()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond51() bool {
	return __ractx.v21 != nil
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3IfInit52() {
	_, __ractx.v21 = __ractx.v9.ExecContext(__ractx.v8,
		__ractx.v0.q(sqlInsertEvent), __ractx.v1.ID(),
		__ractx.v5[__ractx.v18].Seq, __ractx.v5[__ractx.v18].Time,
		__ractx.v5[__ractx.v18].Type, __ractx.v5[__ractx.v18].Dir,
		__ractx.v5[__ractx.v18].Role, __ractx.v5[__ractx.v18].ID,
		__ractx.v5[__ractx.v18].FsSeq, __ractx.v5[__ractx.v18].FsGroup, searchText(__ractx.v19), string(__ractx.v19))
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then53() {
	{
		__ractx.t3 = __ractx.v21
		panic(_ra5c93bbf3Return)
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If50() {
	__ractx._ra5c93bbf3IfInit52()
	if __ractx._ra5c93bbf3Cond51() {
		__ractx._ra5c93bbf3Then53()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Loop44() {
	__ractx._ra5c93bbf3Step45()
	__ractx._ra5c93bbf3Step46()
	__ractx._ra5c93bbf3If47()
	__ractx._ra5c93bbf3If50()
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Range42() {
	__ractx._ra5c93bbf3RangeValue43()
	for __ractx.v18 = range __ractx.t28 {
		if _ra5c93bbf3RunLoop(2, func() {
			__ractx._ra5c93bbf3Loop44()
		}) {
			return
		}
	}
}
