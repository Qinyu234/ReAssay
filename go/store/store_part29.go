package store

import (
	"context"
	"database/sql"
	"time"
)

type _ra5c93bbf3Ctx struct {
	v0     *Store
	v1     *Session
	v2     []Event
	t3     error
	v4     int64
	v5     []Event
	v6     int
	v7     Event
	v8     context.Context
	v9     *sql.Tx
	v10    error
	v11    bool
	v12    string
	v13    error
	v14    int
	v15    error
	v16    int64
	v17    error
	v18    int
	v19    []byte
	v20    error
	v21    error
	v22    sql.Result
	v23    int64
	v24    error
	v25    error
	defers []func()
	t27    []Event
	t28    []Event
}

func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond2() bool {
	return len(__ractx.v2) == 0
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then3() {
	{
		__ractx.t3 = nil
		panic(_ra5c93bbf3Return)
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If1() {
	if __ractx._ra5c93bbf3Cond2() {
		__ractx._ra5c93bbf3Then3()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step4() {
	__ractx.v4 = time.Now().UnixMilli()
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step5() {
	__ractx.v5 = make([]Event, len(__ractx.v2))
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3RangeValue7() {
	__ractx.t27 = __ractx.v2
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond10() bool {
	return __ractx.v7.Type == ""
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step12() {
	__ractx.v7.Type = "message"
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then11() {
	__ractx._ra5c93bbf3Step12()
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If9() {
	if __ractx._ra5c93bbf3Cond10() {
		__ractx._ra5c93bbf3Then11()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Cond14() bool {
	return __ractx.v7.Time == 0
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step16() {
	__ractx.v7.Time = __ractx.v4
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Then15() {
	__ractx._ra5c93bbf3Step16()
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3If13() {
	if __ractx._ra5c93bbf3Cond14() {
		__ractx._ra5c93bbf3Then15()
	}
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Step17() {
	__ractx.v5[__ractx.v6] = __ractx.v7
}
func (__ractx *_ra5c93bbf3Ctx) _ra5c93bbf3Loop8() {
	__ractx._ra5c93bbf3If9()
	__ractx._ra5c93bbf3If13()
	__ractx._ra5c93bbf3Step17()
}
