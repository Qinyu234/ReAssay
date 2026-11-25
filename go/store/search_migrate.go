package store

import (
	"context"
	"database/sql"
)

type searchUpdate struct {
	rowid int64
	text  string
}

func ensureSearchText(db *sql.DB) error {
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := prepareSearch(tx); err != nil {
		return err
	}
	return tx.Commit()
}
func prepareSearch(tx *sql.Tx) error {
	if err := ensureSearchColumn(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(`create index if not exists events_search on events(search_text)`); err != nil {
		return err
	}
	return backfillSearch(tx)
}
func ensureSearchColumn(tx *sql.Tx) error {
	found, err := hasSearchColumn(tx)
	if err != nil || found {
		return err
	}
	_, err = tx.Exec(`alter table events add column search_text text not null default ''`)
	return err
}
func hasSearchColumn(tx *sql.Tx) (bool, error) {
	var count int
	err := tx.QueryRow(`select count(*) from pragma_table_info('events') where name = 'search_text'`).Scan(&count)
	return count > 0, err
}
func backfillSearch(tx *sql.Tx) (result1 error) {
	__ractx := &_rae9789cb0Ctx{v0: tx}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rae9789cb0RecoverReturn(value)
	}()
	defer func() {
		_rae9789cb0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae9789cb0Ctx struct {
	v0     *sql.Tx
	t1     error
	v2     []searchUpdate
	v3     error
	v4     error
	defers []func()
}

func (__ractx *_rae9789cb0Ctx) _rae9789cb0Step3() {
	__ractx.v2, __ractx.v3 = pendingSearch(__ractx.v0)
}
func (__ractx *_rae9789cb0Ctx) _rae9789cb0Cond5() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae9789cb0Ctx) _rae9789cb0Then6() {
	{
		__ractx.t1 = __ractx.v3
		panic(_rae9789cb0Return)
	}
}
func (__ractx *_rae9789cb0Ctx) _rae9789cb0If4() {
	if __ractx._rae9789cb0Cond5() {
		__ractx._rae9789cb0Then6()
	}
}
func (__ractx *_rae9789cb0Ctx) _rae9789cb0Cond8() bool {
	return len(__ractx.v2) == 0
}
func (__ractx *_rae9789cb0Ctx) _rae9789cb0Then9() {
	{
		__ractx.t1 = nil
		panic(_rae9789cb0Return)
	}
}
func (__ractx *_rae9789cb0Ctx) _rae9789cb0If7() {
	if __ractx._rae9789cb0Cond8() {
		__ractx._rae9789cb0Then9()
	}
}
func (__ractx *_rae9789cb0Ctx) _rae9789cb0Cond11() bool {
	return __ractx.v4 != nil
}
