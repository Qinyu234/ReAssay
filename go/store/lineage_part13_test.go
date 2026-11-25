package store

import "testing"

type _ra1e0d99a6Loop struct {
	id        int
	breakLoop bool
}

func _ra1e0d99a6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1e0d99a6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1e0d99a6Return {
		panic(value)
	}
}
func _ra1e0d99a6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1e0d99a6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1e0d99a6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1e0d99a6Loop)
	if !_ra1e0d99a6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1e0d99a6LoopMatches(signal _ra1e0d99a6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1e0d99a6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1e0d99a6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCreateChildRejectsKilledParent(t *testing.T) {
	__ractx := &_raa737b316Ctx{v0: t}
	defer func() {
		value := recover()
		_raa737b316RecoverReturn(value)
	}()
	defer func() {
		_raa737b316RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa737b316Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     error
	v5     error
	v6     error
	v7     int
	v8     error
	v9     *Session
	v10    error
	v11    error
	v12    error
	v13    error
	v14    error
	defers []func()
}

func (__ractx *_raa737b316Ctx) _raa737b316Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_raa737b316Ctx) _raa737b316Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Create(`/work/root`, "deepseek", "flash")
}
func (__ractx *_raa737b316Ctx) _raa737b316Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa737b316Ctx) _raa737b316Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
