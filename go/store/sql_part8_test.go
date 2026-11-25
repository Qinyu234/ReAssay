package store

import "testing"

func _rad9bb9e11RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad9bb9e11Loop)
	if !_rad9bb9e11LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad9bb9e11LoopMatches(signal _rad9bb9e11Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad9bb9e11All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad9bb9e11Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestListAndSummarize(t *testing.T) {
	__ractx := &_ra634e7aaeCtx{v0: t}
	defer func() {
		value := recover()
		_ra634e7aaeRecoverReturn(value)
	}()
	defer func() {
		_ra634e7aaeRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra634e7aaeCtx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     error
	v5     *Session
	v6     error
	v7     []*Session
	v8     map[string]Summary
	v9     *Session
	v10    Summary
	v11    Summary
	defers []func()
	t13    []*Session
}

func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Resume(`/work/a`, "deepseek", "flash")
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeThen5() {
	__ractx._ra634e7aaeStep6()
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeIf3() {
	if __ractx._ra634e7aaeCond4() {
		__ractx._ra634e7aaeThen5()
	}
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeCond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeIfInit9() {
	__ractx.v4 = __ractx.v2.Append(Event{Role: "user", Content: "ask"},
		Event{Role: "assistant", Content: "answer", Input: 100, Cached: 40, Output: 20, TTFTMs: 300, Ms: 900})
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeThen10() {
	__ractx._ra634e7aaeStep11()
}
