package store

import "testing"

func _ra3705eda2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3705eda2Loop)
	if !_ra3705eda2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3705eda2LoopMatches(signal _ra3705eda2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3705eda2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3705eda2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSessionAppendAfterKillRejected(t *testing.T) {
	__ractx := &_raf70f58b2Ctx{v0: t}
	defer func() {
		value := recover()
		_raf70f58b2RecoverReturn(value)
	}()
	defer func() {
		_raf70f58b2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf70f58b2Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     *Session
	v5     error
	v6     error
	v7     error
	v8     error
	v9     *Session
	defers []func()
}

func (__ractx *_raf70f58b2Ctx) _raf70f58b2Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Create(`/work/a`, "deepseek", "flash")
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Then5() {
	__ractx._raf70f58b2Step6()
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2If3() {
	if __ractx._raf70f58b2Cond4() {
		__ractx._raf70f58b2Then5()
	}
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Step7() {
	__ractx.v4, __ractx.v3 = __ractx.v1.Load(__ractx.v2.ID())
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Cond9() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Then10() {
	__ractx._raf70f58b2Step11()
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2If8() {
	if __ractx._raf70f58b2Cond9() {
		__ractx._raf70f58b2Then10()
	}
}
