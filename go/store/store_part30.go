package store

import "context"

func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Range6() {
	__ractx._ra5c93bbf3RangeValue7()
	for __ractx.v6, __ractx.v7 = range __ractx.t27 {
		if _ra5c93bbf3RunLoop(1, func() {
			__ractx._ra5c93bbf3Loop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step18() {
	__ractx.v8 = context.Background()
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step19() {
	__ractx.v9, __ractx.v10 = __ractx.v0.db.BeginTx(__ractx.v8, nil)
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond21() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then22() {
	{
		__ractx.t3 = __ractx.v10
		panic(_ra5c93bbf3Return)
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If20() {
	if __ractx._ra5c93bbf3Cond21() {
		__ractx._ra5c93bbf3Then22()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step23() {
	__ractx.v11 = false
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond25() bool {
	return __ractx.v0.lock != ""
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond28() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3IfInit29() {
	__ractx.v13 = __ractx.v9.QueryRowContext(__ractx.v8, __ractx.v0.q(__ractx.v0.lock), __ractx.v1.ID()).Scan(&__ractx.v12)
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then30() {
	{
		__ractx.t3 = __ractx.v13
		panic(_ra5c93bbf3Return)
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If27() {
	__ractx._ra5c93bbf3IfInit29()
	if __ractx._ra5c93bbf3Cond28() {
		__ractx._ra5c93bbf3Then30()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then26() {
	{
		__ractx.v12 = *new(string)
	}
	__ractx._ra5c93bbf3If27()
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If24() {
	if __ractx._ra5c93bbf3Cond25() {
		__ractx._ra5c93bbf3Then26()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond32() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3IfInit33() {
	__ractx.v15 = __ractx.v9.QueryRowContext(__ractx.v8, __ractx.v0.q(sqlCountKill), __ractx.v1.ID()).Scan(&__ractx.v14)
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then34() {
	{
		__ractx.t3 = __ractx.v15
		panic(_ra5c93bbf3Return)
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If31() {
	__ractx._ra5c93bbf3IfInit33()
	if __ractx._ra5c93bbf3Cond32() {
		__ractx._ra5c93bbf3Then34()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond36() bool {
	return __ractx.v14 > 0
}
