package store

import "testing"

func _rabbfe11bbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabbfe11bbReturn {
		panic(value)
	}
}
func _rabbfe11bbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabbfe11bbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabbfe11bbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabbfe11bbLoop)
	if !_rabbfe11bbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabbfe11bbLoopMatches(signal _rabbfe11bbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabbfe11bbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabbfe11bbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestChildrenOrderAndContents(t *testing.T) {
	__ractx := &_ra1e0d99a6Ctx{v0: t}
	defer func() {
		value := recover()
		_ra1e0d99a6RecoverReturn(value)
	}()
	defer func() {
		_ra1e0d99a6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1e0d99a6Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     *Session
	v5     *Session
	v6     *Session
	v7     *Session
	v8     error
	v9     error
	v10    []*Session
	v11    []string
	v12    int
	v13    *Session
	v14    []*Session
	v15    []*Session
	v16    []*Session
	defers []func()
	t18    []*Session
}

func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Create(`/work/root`, "deepseek", "flash")
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then5() {
	__ractx._ra1e0d99a6Step6()
}
