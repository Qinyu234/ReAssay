package store

import "database/sql"

var _raf10ef715Return = &struct{}{}

type _raf10ef715Loop struct {
	id        int
	breakLoop bool
}

func _raf10ef715RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf10ef715RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf10ef715Return {
		panic(value)
	}
}
func _raf10ef715RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf10ef715RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf10ef715RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf10ef715Loop)
	if !_raf10ef715LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf10ef715LoopMatches(signal _raf10ef715Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf10ef715All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf10ef715Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func pendingEventIDs(tx *sql.Tx) (result1 []eventIDUpdate, result2 error) {
	__ractx := &_rac85f5bd3Ctx{v0: tx}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rac85f5bd3RecoverReturn(value)
	}()
	defer func() {
		_rac85f5bd3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac85f5bd3Ctx struct {
	v0     *sql.Tx
	t1     []eventIDUpdate
	t2     error
	v3     *sql.Rows
	v4     error
	v5     []eventIDUpdate
	v6     eventIDUpdate
	v7     string
	v8     error
	v9     Event
	v10    error
	defers []func()
}

func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Step1() {
	__ractx.v3, __ractx.v4 = __ractx.v0.Query(`select rowid, payload from events where id = '' limit 500`)
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Then4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_rac85f5bd3Return)
	}
}
