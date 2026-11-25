package store

import (
	"database/sql"
	"fmt"
)

func backfillEventIDs(tx *sql.Tx) (result1 error) {
	__ractx := &_raf10ef715Ctx{v0: tx}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raf10ef715RecoverReturn(value)
	}()
	defer func() {
		_raf10ef715RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf10ef715Ctx struct {
	v0     *sql.Tx
	t1     error
	v2     []eventIDUpdate
	v3     error
	v4     eventIDUpdate
	v5     error
	defers []func()
	t7     []eventIDUpdate
}

func (__ractx *_raf10ef715Ctx) _raf10ef715Step3() {
	__ractx.v2, __ractx.v3 = pendingEventIDs(__ractx.v0)
}
func (__ractx *_raf10ef715Ctx) _raf10ef715Cond5() bool {
	return __ractx.v3 != nil || len(__ractx.v2) == 0
}
func (__ractx *_raf10ef715Ctx) _raf10ef715Then6() {
	{
		__ractx.t1 = __ractx.v3
		panic(_raf10ef715Return)
	}
}
func (__ractx *_raf10ef715Ctx) _raf10ef715If4() {
	if __ractx._raf10ef715Cond5() {
		__ractx._raf10ef715Then6()
	}
}
func (__ractx *_raf10ef715Ctx) _raf10ef715RangeValue8() {
	__ractx.t7 = __ractx.v2
}
func (__ractx *_raf10ef715Ctx) _raf10ef715Cond11() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raf10ef715Ctx) _raf10ef715IfInit12() {
	_, __ractx.v5 = __ractx.v0.Exec(`update events set id = ? where rowid = ?`, __ractx.v4.id, __ractx.v4.rowid)
}
func (__ractx *_raf10ef715Ctx) _raf10ef715Then13() {
	{
		__ractx.t1 = fmt.Errorf("backfill event id %d: %w", __ractx.v4.rowid, __ractx.v5)
		panic(_raf10ef715Return)
	}
}
func (__ractx *_raf10ef715Ctx) _raf10ef715If10() {
	__ractx._raf10ef715IfInit12()
	if __ractx._raf10ef715Cond11() {
		__ractx._raf10ef715Then13()
	}
}
func (__ractx *_raf10ef715Ctx) _raf10ef715Loop9() {
	__ractx._raf10ef715If10()
}
func (__ractx *_raf10ef715Ctx) _raf10ef715Range7() {
	__ractx._raf10ef715RangeValue8()
	for _, __ractx.v4 = range __ractx.t7 {
		if _raf10ef715RunLoop(2, func() {
			__ractx._raf10ef715Loop9()
		}) {
			return
		}
	}
}
func (__ractx *_raf10ef715Ctx) _raf10ef715Loop2() {
	__ractx._raf10ef715Step3()
	__ractx._raf10ef715If4()
	__ractx._raf10ef715Range7()
}
func (__ractx *_raf10ef715Ctx) _raf10ef715For1() {
	for {
		if _raf10ef715RunLoop(1, func() {
			__ractx._raf10ef715Loop2()
		}) {
			return
		}
	}
}
func (__ractx *_raf10ef715Ctx) execute() {
	__ractx._raf10ef715For1()
}
