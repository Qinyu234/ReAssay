package store

import (
	"context"
	"database/sql"
)

type eventIDUpdate struct {
	rowid int64
	id    string
}

func ensureEventIDs(db *sql.DB) (result1 error) {
	__ractx := &_ra3aed8e05Ctx{v0: db}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra3aed8e05RecoverReturn(value)
	}()
	defer func() {
		_ra3aed8e05RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3aed8e05Ctx struct {
	v0     *sql.DB
	t1     error
	v2     *sql.Tx
	v3     error
	v4     error
	v5     error
	v6     error
	defers []func()
}

func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05Step1() {
	__ractx.v2, __ractx.v3 = __ractx.v0.BeginTx(context.Background(), nil)
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05Then4() {
	{
		__ractx.t1 = __ractx.v3
		panic(_ra3aed8e05Return)
	}
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05If2() {
	if __ractx._ra3aed8e05Cond3() {
		__ractx._ra3aed8e05Then4()
	}
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05Cond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05IfInit7() {
	__ractx.v4 = ensureEventIDColumn(__ractx.v2)
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05Then8() {
	{
		__ractx.t1 = __ractx.v4
		panic(_ra3aed8e05Return)
	}
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05If5() {
	__ractx._ra3aed8e05IfInit7()
	if __ractx._ra3aed8e05Cond6() {
		__ractx._ra3aed8e05Then8()
	}
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05Cond10() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05IfInit11() {
	__ractx.v5 = backfillEventIDs(__ractx.v2)
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05Then12() {
	{
		__ractx.t1 = __ractx.v5
		panic(_ra3aed8e05Return)
	}
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05If9() {
	__ractx._ra3aed8e05IfInit11()
	if __ractx._ra3aed8e05Cond10() {
		__ractx._ra3aed8e05Then12()
	}
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05Cond14() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05IfInit15() {
	_,
		__ractx.v6 = __ractx.v2.Exec("create unique index if not exists events_id on events(sessio" +
		"n_id, id) where id <> ''")
}
