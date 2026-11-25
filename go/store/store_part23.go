package store

import "database/sql"

func _raab43bfdcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raab43bfdcLoop)
	if !_raab43bfdcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raab43bfdcLoopMatches(signal _raab43bfdcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raab43bfdcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raab43bfdcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Store) List() (result1 []*Session, result2 error) {
	__ractx := &_ra6d9fe11aCtx{v0: s}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra6d9fe11aRecoverReturn(value)
	}()
	defer func() {
		_ra6d9fe11aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6d9fe11aCtx struct {
	v0     *Store
	t1     []*Session
	t2     error
	v3     *sql.Rows
	v4     error
	v5     []*Session
	v6     *Session
	v7     error
	v8     error
	v9     *Session
	v10    error
	defers []func()
	t12    []*Session
}

func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aStep1() {
	__ractx.v3, __ractx.v4 = __ractx.v0.db.Query(__ractx.v0.q(sqlSelectAll))
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aThen4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_ra6d9fe11aReturn)
	}
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aIf2() {
	if __ractx._ra6d9fe11aCond3() {
		__ractx._ra6d9fe11aThen4()
	}
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aCond6() bool {
	return __ractx.v3.Next()
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aStep8() {
	__ractx.v6, __ractx.v7 = scanSession(__ractx.v0, __ractx.v3)
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aCond10() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aThen11() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v7
		panic(_ra6d9fe11aReturn)
	}
}
