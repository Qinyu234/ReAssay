package store

import "database/sql"

func _raad526d9dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raad526d9dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func prepareStore(db *sql.DB, rebind func(string) string, lock string) (result1 *Store, result2 error) {
	__ractx := &_ra34bd90aCtx{v0: db, v1: rebind, v2: lock}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra34bd90aRecoverReturn(value)
	}()
	defer func() {
		_ra34bd90aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra34bd90aCtx struct {
	v0     *sql.DB
	v1     func(string) string
	v2     string
	t3     *Store
	t4     error
	v5     string
	v6     error
	v7     error
	v8     error
	defers []func()
	t10    []string
}

func (__ractx *_ra34bd90aCtx) _ra34bd90aRangeValue2() {
	__ractx.t10 = schemaStatements()
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aCond5() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aIfInit6() {
	_, __ractx.v6 = __ractx.v0.Exec(__ractx.v5)
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aStep8() {
	__ractx.v0.Close()
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aThen7() {
	__ractx._ra34bd90aStep8()
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v6
		panic(_ra34bd90aReturn)
	}
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aIf4() {
	__ractx._ra34bd90aIfInit6()
	if __ractx._ra34bd90aCond5() {
		__ractx._ra34bd90aThen7()
	}
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aLoop3() {
	__ractx._ra34bd90aIf4()
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aRange1() {
	__ractx._ra34bd90aRangeValue2()
	for _, __ractx.v5 = range __ractx.t10 {
		if _ra34bd90aRunLoop(1, func() {
			__ractx._ra34bd90aLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aCond10() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aIfInit11() {
	__ractx.v7 = ensureSearchText(__ractx.v0)
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aStep13() {
	__ractx.v0.Close()
}
