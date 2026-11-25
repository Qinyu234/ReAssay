package kernel

import (
	"reassay/world"
	"testing"
)

func _ra8480cfadLoopMatches(signal _ra8480cfadLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8480cfadAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8480cfadAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestWriteFileNoOpProducesNoRecord(t *testing.T) {
	__ractx := &_ra79d38aedCtx{v0: t}
	defer func() {
		value := recover()
		_ra79d38aedRecoverReturn(value)
	}()
	defer func() {
		_ra79d38aedRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra79d38aedCtx struct {
	v0     *testing.T
	v1     *K
	v2     error
	v3     error
	v4     []world.Record
	v5     error
	defers []func()
}

func (__ractx *_ra79d38aedCtx) _ra79d38aedStep1() {
	__ractx.v1 = openK(__ractx.v0)
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedIfInit4() {
	_, __ractx.v2 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("same"), "")
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedThen5() {
	__ractx._ra79d38aedStep6()
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedIf2() {
	__ractx._ra79d38aedIfInit4()
	if __ractx._ra79d38aedCond3() {
		__ractx._ra79d38aedThen5()
	}
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedIfInit9() {
	_, __ractx.v3 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("same"), Digest([]byte("same")))
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedStep11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedThen10() {
	__ractx._ra79d38aedStep11()
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedIf7() {
	__ractx._ra79d38aedIfInit9()
	if __ractx._ra79d38aedCond8() {
		__ractx._ra79d38aedThen10()
	}
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedStep12() {
	__ractx.v4, __ractx.v5 = __ractx.v1.Chain().Records()
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedCond14() bool {
	return __ractx.v5 != nil
}
