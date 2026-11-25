package store

import (
	"database/sql"
	"strconv"
	"strings"
)

type _raa7a6500dCtx struct {
	v0     *Store
	t1     string
	t2     error
	v3     *sql.Rows
	v4     error
	v5     int
	v6     string
	v7     error
	v8     int
	v9     error
	v10    error
	defers []func()
}

func (__ractx *_raa7a6500dCtx) _raa7a6500dStep1() {
	__ractx.v3, __ractx.v4 = __ractx.v0.db.Query(__ractx.v0.q(sqlSelectIDs))
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dThen4() {
	{
		__ractx.t1, __ractx.t2 = "", __ractx.v4
		panic(_raa7a6500dReturn)
	}
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dIf2() {
	if __ractx._raa7a6500dCond3() {
		__ractx._raa7a6500dThen4()
	}
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dStep5() {
	__ractx.v5 = 0
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dCond7() bool {
	return __ractx.v3.Next()
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dCond10() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dIfInit11() {
	__ractx.v7 = __ractx.v3.Scan(&__ractx.v6)
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dThen12() {
	{
		__ractx.t1, __ractx.t2 = "", __ractx.v7
		panic(_raa7a6500dReturn)
	}
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dIf9() {
	__ractx._raa7a6500dIfInit11()
	if __ractx._raa7a6500dCond10() {
		__ractx._raa7a6500dThen12()
	}
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dCond14() bool {
	return __ractx.v9 == nil && __ractx.v8 > __ractx.v5
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dIfInit15() {
	__ractx.v8, __ractx.v9 = strconv.Atoi(strings.TrimPrefix(__ractx.v6, "s"))
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dStep17() {
	__ractx.v5 = __ractx.v8
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dThen16() {
	__ractx._raa7a6500dStep17()
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dIf13() {
	__ractx._raa7a6500dIfInit15()
	if __ractx._raa7a6500dCond14() {
		__ractx._raa7a6500dThen16()
	}
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dLoop8() {
	{
		__ractx.v6 = *new(string)
	}
	__ractx._raa7a6500dIf9()
	__ractx._raa7a6500dIf13()
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dFor6() {
	for __ractx._raa7a6500dCond7() {
		if _raa7a6500dRunLoop(1, func() {
			__ractx._raa7a6500dLoop8()
		}) {
			return
		}
	}
}
