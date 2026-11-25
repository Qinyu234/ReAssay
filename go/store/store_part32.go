package store

import "fmt"

func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step54() {
	__ractx.v22, __ractx.v10 = __ractx.v9.ExecContext(__ractx.v8, __ractx.v0.q(sqlTouch), __ractx.v4, __ractx.v1.ID())
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond56() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then57() {
	{
		__ractx.t3 = __ractx.v10
		panic(_ra5c93bbf3Return)
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If55() {
	if __ractx._ra5c93bbf3Cond56() {
		__ractx._ra5c93bbf3Then57()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond59() bool {
	return __ractx.v24 == nil && __ractx.v23 == 0
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3IfInit60() {
	__ractx.v23, __ractx.v24 = __ractx.v22.RowsAffected()
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then61() {
	{
		__ractx.t3 = fmt.Errorf("no session named %s", __ractx.v1.ID())
		panic(_ra5c93bbf3Return)
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If58() {
	__ractx._ra5c93bbf3IfInit60()
	if __ractx._ra5c93bbf3Cond59() {
		__ractx._ra5c93bbf3Then61()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond63() bool {
	return __ractx.v25 != nil
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3IfInit64() {
	__ractx.v25 = __ractx.v9.Commit()
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then65() {
	{
		__ractx.t3 = __ractx.v25
		panic(_ra5c93bbf3Return)
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If62() {
	__ractx._ra5c93bbf3IfInit64()
	if __ractx._ra5c93bbf3Cond63() {
		__ractx._ra5c93bbf3Then65()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step66() {
	__ractx.v11 = true
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step67() {
	__ractx.v1.Events = append(__ractx.v1.Events, __ractx.v5...)
}
