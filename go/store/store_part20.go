package store

import "database/sql"

func _ra35bcb1daAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Store) Resume(cwd, provider, model string) (result1 *Session, result2 error) {
	__ractx := &_ra369e926cCtx{v0: s, v1: cwd, v2: provider, v3: model}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_ra369e926cRecoverReturn(value)
	}()
	defer func() {
		_ra369e926cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra369e926cCtx struct {
	v0     *Store
	v1     string
	v2     string
	v3     string
	t4     *Session
	t5     error
	v6     string
	v7     *sql.Row
	v8     *Session
	v9     error
	v10    error
	defers []func()
}

func (__ractx *_ra369e926cCtx) _ra369e926cStep1() {
	__ractx.v6 = ProjectKey(__ractx.v1)
}
func (__ractx *_ra369e926cCtx) _ra369e926cStep2() {
	__ractx.v7 = __ractx.v0.db.QueryRow(__ractx.v0.q(sqlSelectCombo), __ractx.v2, __ractx.v3, __ractx.v6)
}
func (__ractx *_ra369e926cCtx) _ra369e926cStep3() {
	__ractx.v8, __ractx.v9 = scanSession(__ractx.v0, __ractx.v7)
}
func (__ractx *_ra369e926cCtx) _ra369e926cCond5() bool {
	return __ractx.v9 == nil
}
func (__ractx *_ra369e926cCtx) _ra369e926cCond8() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra369e926cCtx) _ra369e926cIfInit9() {
	__ractx.v10 = __ractx.v0.loadEvents(__ractx.v8)
}
func (__ractx *_ra369e926cCtx) _ra369e926cThen10() {
	{
		__ractx.t4, __ractx.t5 = nil, __ractx.v10
		panic(_ra369e926cReturn)
	}
}
func (__ractx *_ra369e926cCtx) _ra369e926cIf7() {
	__ractx._ra369e926cIfInit9()
	if __ractx._ra369e926cCond8() {
		__ractx._ra369e926cThen10()
	}
}
func (__ractx *_ra369e926cCtx) _ra369e926cThen6() {
	__ractx._ra369e926cIf7()
	{
		__ractx.t4, __ractx.t5 = __ractx.v8, nil
		panic(_ra369e926cReturn)
	}
}
func (__ractx *_ra369e926cCtx) _ra369e926cIf4() {
	if __ractx._ra369e926cCond5() {
		__ractx._ra369e926cThen6()
	}
}
func (__ractx *_ra369e926cCtx) _ra369e926cCond12() bool {
	return __ractx.v9 != sql.ErrNoRows
}
func (__ractx *_ra369e926cCtx) _ra369e926cThen13() {
	{
		__ractx.t4, __ractx.t5 = nil, __ractx.v9
		panic(_ra369e926cReturn)
	}
}
func (__ractx *_ra369e926cCtx) _ra369e926cIf11() {
	if __ractx._ra369e926cCond12() {
		__ractx._ra369e926cThen13()
	}
}
