package store

import (
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"
)

type _raf34a452cCtx struct {
	v0     *Store
	v1     string
	v2     int
	t3     []*Session
	t4     error
	v5     string
	v6     *sql.Rows
	v7     error
	v8     []*Session
	v9     *Session
	v10    error
	v11    error
	v12    error
	defers []func()
}

func (__ractx *_raf34a452cCtx) _raf34a452cStep1() {
	__ractx.v1 = strings.TrimSpace(__ractx.v1)
}
func (__ractx *_raf34a452cCtx) _raf34a452cCond3() bool {
	return __ractx.v1 == ""
}
func (__ractx *_raf34a452cCtx) _raf34a452cThen4() {
	{
		__ractx.t3, __ractx.t4 = nil, errors.New("search query must not be empty")
		panic(_raf34a452cReturn)
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cIf2() {
	if __ractx._raf34a452cCond3() {
		__ractx._raf34a452cThen4()
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cCond6() bool {
	return utf8.RuneCountInString(__ractx.v1) > 256
}
func (__ractx *_raf34a452cCtx) _raf34a452cThen7() {
	{
		__ractx.t3, __ractx.t4 = nil, errors.New("search query must not exceed 256 characters")
		panic(_raf34a452cReturn)
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cIf5() {
	if __ractx._raf34a452cCond6() {
		__ractx._raf34a452cThen7()
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cCond9() bool {
	return __ractx.v2 <= 0
}
func (__ractx *_raf34a452cCtx) _raf34a452cStep11() {
	__ractx.v2 = 50
}
func (__ractx *_raf34a452cCtx) _raf34a452cThen10() {
	__ractx._raf34a452cStep11()
}
func (__ractx *_raf34a452cCtx) _raf34a452cIf8() {
	if __ractx._raf34a452cCond9() {
		__ractx._raf34a452cThen10()
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cCond13() bool {
	return __ractx.v2 > 200
}
func (__ractx *_raf34a452cCtx) _raf34a452cStep15() {
	__ractx.v2 = 200
}
func (__ractx *_raf34a452cCtx) _raf34a452cThen14() {
	__ractx._raf34a452cStep15()
}
func (__ractx *_raf34a452cCtx) _raf34a452cIf12() {
	if __ractx._raf34a452cCond13() {
		__ractx._raf34a452cThen14()
	}
}
func (__ractx *_raf34a452cCtx) _raf34a452cStep16() {
	__ractx.v5 = foldText(__ractx.v1)
}
func (__ractx *_raf34a452cCtx) _raf34a452cStep17() {
	__ractx.v6, __ractx.v7 = __ractx.v0.db.Query(__ractx.v0.q(sqlSearchSessions),
		__ractx.v5, __ractx.v5, __ractx.v5, __ractx.v5, __ractx.v5, __ractx.v5, __ractx.v5, __ractx.v2)
}
func (__ractx *_raf34a452cCtx) _raf34a452cCond19() bool {
	return __ractx.v7 != nil
}
