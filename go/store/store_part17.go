package store

import (
	"database/sql"
	"strings"
)

func _ra8c309d2aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8c309d2aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8c309d2aReturn {
		panic(value)
	}
}
func _ra8c309d2aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8c309d2aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8c309d2aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8c309d2aLoop)
	if !_ra8c309d2aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8c309d2aLoopMatches(signal _ra8c309d2aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8c309d2aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8c309d2aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Store) Children(parent string) (result1 []*Session, result2 error) {
	__ractx := &_ra35bcb1daCtx{v0: s, v1: parent}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra35bcb1daRecoverReturn(value)
	}()
	defer func() {
		_ra35bcb1daRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra35bcb1daCtx struct {
	v0     *Store
	v1     string
	t2     []*Session
	t3     error
	v4     *sql.Rows
	v5     error
	v6     []*Session
	v7     *Session
	v8     error
	v9     error
	v10    *Session
	v11    error
	defers []func()
	t13    []*Session
}

func (__ractx *_ra35bcb1daCtx) _ra35bcb1daCond2() bool {
	return strings.TrimSpace(__ractx.v1) == ""
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daThen3() {
	{
		__ractx.t2, __ractx.t3 = []*Session{}, nil
		panic(_ra35bcb1daReturn)
	}
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daIf1() {
	if __ractx._ra35bcb1daCond2() {
		__ractx._ra35bcb1daThen3()
	}
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daStep4() {
	__ractx.v4, __ractx.v5 = __ractx.v0.db.Query(__ractx.v0.q(sqlSelectChildren), __ractx.v1)
}
