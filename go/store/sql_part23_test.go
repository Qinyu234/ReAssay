package store

import "testing"

func _ra850701ccRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra850701ccRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra850701ccReturn {
		panic(value)
	}
}
func _ra850701ccRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra850701ccRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra850701ccRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra850701ccLoop)
	if !_ra850701ccLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra850701ccLoopMatches(signal _ra850701ccLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra850701ccAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra850701ccAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestDatabasePath(t *testing.T) {
	__ractx := &_ra9f106fecCtx{v0: t}
	defer func() {
		value := recover()
		_ra9f106fecRecoverReturn(value)
	}()
	defer func() {
		_ra9f106fecRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9f106fecCtx struct {
	v0 *testing.T
	v1 string
	v2 string
	v3 string
	v4 []struct {
		url  string
		want string
	}
	v5 struct {
		url  string
		want string
	}
	v6 string
	v7 error
	v8 []struct {
		url  string
		says string
	}
	v9 struct {
		url  string
		says string
	}
	v10    string
	v11    error
	defers []func()
	t13    []struct {
		url  string
		want string
	}
	t14 []struct {
		url  string
		says string
	}
}
