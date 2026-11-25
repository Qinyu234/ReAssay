package store

import "database/sql"

func (__ractx *_ra369e926cCtx) execute() {
	__ractx._ra369e926cStep1()
	__ractx._ra369e926cStep2()
	__ractx._ra369e926cStep3()
	__ractx._ra369e926cIf4()
	__ractx._ra369e926cIf11()
	{
		__ractx.t4, __ractx.t5 = __ractx.v0.insertSession(__ractx.v1, __ractx.v2, __ractx.v3)
		panic(_ra369e926cReturn)
	}
}

var _ra369e926cReturn = &struct{}{}

type _ra369e926cLoop struct {
	id        int
	breakLoop bool
}

func _ra369e926cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra369e926cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra369e926cReturn {
		panic(value)
	}
}
func _ra369e926cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra369e926cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra369e926cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra369e926cLoop)
	if !_ra369e926cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra369e926cLoopMatches(signal _ra369e926cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra369e926cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra369e926cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Store) Load(id string) (result1 *Session, result2 error) {
	__ractx := &_raab43bfdcCtx{v0: s, v1: id}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_raab43bfdcRecoverReturn(value)
	}()
	defer func() {
		_raab43bfdcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raab43bfdcCtx struct {
	v0     *Store
	v1     string
	t2     *Session
	t3     error
	v4     *sql.Row
	v5     *Session
	v6     error
	v7     error
	defers []func()
}

func (__ractx *_raab43bfdcCtx) _raab43bfdcStep1() {
	__ractx.v4 = __ractx.v0.db.QueryRow(__ractx.v0.q(sqlSelectByID), __ractx.v1)
}
