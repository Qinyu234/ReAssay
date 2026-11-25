package store

import (
	"database/sql"
	"fmt"
)

func applySearchUpdates(tx *sql.Tx, updates []searchUpdate) error {
	for _, item := range updates {
		if _, err := tx.Exec(`update events set search_text = ? where rowid = ?`, item.text, item.rowid); err != nil {
			return fmt.Errorf("backfill event %d: %w", item.rowid, err)
		}
	}
	return nil
}
func pendingSearch(tx *sql.Tx) (result1 []searchUpdate, result2 error) {
	__ractx := &_rae99794e4Ctx{v0: tx}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rae99794e4RecoverReturn(value)
	}()
	defer func() {
		_rae99794e4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae99794e4Ctx struct {
	v0     *sql.Tx
	t1     []searchUpdate
	t2     error
	v3     *sql.Rows
	v4     error
	v5     []searchUpdate
	v6     searchUpdate
	v7     string
	v8     error
	defers []func()
}

func (__ractx *_rae99794e4Ctx) _rae99794e4Step1() {
	__ractx.v3, __ractx.v4 = __ractx.v0.Query(`select rowid, payload from events where search_text = '' limit 500`)
}
func (__ractx *_rae99794e4Ctx) _rae99794e4Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rae99794e4Ctx) _rae99794e4Then4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_rae99794e4Return)
	}
}
func (__ractx *_rae99794e4Ctx) _rae99794e4If2() {
	if __ractx._rae99794e4Cond3() {
		__ractx._rae99794e4Then4()
	}
}
func (__ractx *_rae99794e4Ctx) _rae99794e4Cond6() bool {
	return __ractx.v3.Next()
}
func (__ractx *_rae99794e4Ctx) _rae99794e4Cond9() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rae99794e4Ctx) _rae99794e4IfInit10() {
	__ractx.v8 = __ractx.v3.Scan(&__ractx.v6.rowid, &__ractx.v7)
}
func (__ractx *_rae99794e4Ctx) _rae99794e4Then11() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v8
		panic(_rae99794e4Return)
	}
}
func (__ractx *_rae99794e4Ctx) _rae99794e4If8() {
	__ractx._rae99794e4IfInit10()
	if __ractx._rae99794e4Cond9() {
		__ractx._rae99794e4Then11()
	}
}
func (__ractx *_rae99794e4Ctx) _rae99794e4Step12() {
	__ractx.v6.text = searchText([]byte(__ractx.v7))
}
func (__ractx *_rae99794e4Ctx) _rae99794e4Step13() {
	__ractx.v5 = append(__ractx.v5, __ractx.v6)
}
func (__ractx *_rae99794e4Ctx) _rae99794e4Loop7() {
	{
		__ractx.v6 = *new(searchUpdate)
	}
	{
		__ractx.v7 = *new(string)
	}
	__ractx._rae99794e4If8()
	__ractx._rae99794e4Step12()
	__ractx._rae99794e4Step13()
}
