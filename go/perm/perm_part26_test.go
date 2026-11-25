package perm

import "testing"

func _raed50e717RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raed50e717RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raed50e717RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raed50e717Loop)
	if !_raed50e717LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raed50e717LoopMatches(signal _raed50e717Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raed50e717All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raed50e717Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestGrantValidatesInput(t *testing.T) {
	__ractx := &_ra7a24114bCtx{v0: t}
	defer func() {
		value := recover()
		_ra7a24114bRecoverReturn(value)
	}()
	defer func() {
		_ra7a24114bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7a24114bCtx struct {
	v0     *testing.T
	v1     error
	v2     Options
	v3     error
	v4     error
	v5     error
	defers []func()
}

func (__ractx *_ra7a24114bCtx) _ra7a24114bCond2() bool {
	return __ractx.v1 == nil
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bIfInit3() {
	_, __ractx.v1 = Grant(Options{Kinds: []Kind{Kind("root")}})
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bStep5() {
	__ractx.v0.Fatal("an unknown kind should be rejected")
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bThen4() {
	__ractx._ra7a24114bStep5()
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bIf1() {
	__ractx._ra7a24114bIfInit3()
	if __ractx._ra7a24114bCond2() {
		__ractx._ra7a24114bThen4()
	}
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bStep6() {
	__ractx.v2 = testOptions()
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bStep7() {
	__ractx.v2.Scope.PathPrefix = "/src"
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bCond9() bool {
	return __ractx.v3 == nil
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bIfInit10() {
	_, __ractx.v3 = Grant(__ractx.v2)
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bStep12() {
	__ractx.v0.Fatal("an absolute path prefix should be rejected")
}
