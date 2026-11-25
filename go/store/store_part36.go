package store

import (
	"database/sql"
	"strings"
)

func _ra9abd28cdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Store) loadManyEvents(sessions []*Session) (result1 error) {
	__ractx := &_raae57a9d0Ctx{v0: s, v1: sessions}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_raae57a9d0RecoverReturn(value)
	}()
	defer func() {
		_raae57a9d0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raae57a9d0Ctx struct {
	v0     *Store
	v1     []*Session
	t2     error
	v3     string
	v4     []any
	v5     map[string]*Session
	v6     *Session
	v7     *sql.Rows
	v8     error
	v9     string
	v10    string
	v11    error
	v12    Event
	v13    error
	defers []func()
	t15    []*Session
}

func (__ractx *_raae57a9d0Ctx) _raae57a9d0Cond2() bool {
	return len(__ractx.v1) == 0
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Then3() {
	{
		__ractx.t2 = nil
		panic(_raae57a9d0Return)
	}
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0If1() {
	if __ractx._raae57a9d0Cond2() {
		__ractx._raae57a9d0Then3()
	}
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Step4() {
	__ractx.v3 = strings.TrimSuffix(strings.Repeat("?,", len(__ractx.v1)), ",")
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Step5() {
	__ractx.v4 = make([]any, 0, len(__ractx.v1))
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Step6() {
	__ractx.v5 = make(map[string]*Session, len(__ractx.v1))
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0RangeValue8() {
	__ractx.t15 = __ractx.v1
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Step10() {
	__ractx.v4 = append(__ractx.v4, __ractx.v6.ID())
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Step11() {
	__ractx.v5[__ractx.v6.ID()] = __ractx.v6
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Loop9() {
	__ractx._raae57a9d0Step10()
	__ractx._raae57a9d0Step11()
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Range7() {
	__ractx._raae57a9d0RangeValue8()
	for _, __ractx.v6 = range __ractx.t15 {
		if _raae57a9d0RunLoop(1, func() {
			__ractx._raae57a9d0Loop9()
		}) {
			return
		}
	}
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Step12() {
	__ractx.v7,
		__ractx.v8 = __ractx.v0.db.Query(`select session_id, payload from events where session_id in (`+
		__ractx.v3+`) order by session_id, seq`, __ractx.v4...)
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Cond14() bool {
	return __ractx.v8 != nil
}
