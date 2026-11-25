package kernel

import (
	"reassay/world"
	"testing"
)

func TestApplyRollsBackWholeGroup(t *testing.T) {
	__ractx := &_rabadffcddCtx{v0: t}
	defer func() {
		value := recover()
		_rabadffcddRecoverReturn(value)
	}()
	defer func() {
		_rabadffcddRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rabadffcddCtx struct {
	v0     *testing.T
	v1     *K
	v2     []world.Op
	v3     error
	v4     error
	v5     []world.Record
	v6     error
	v7     bool
	v8     error
	defers []func()
}

func (__ractx *_rabadffcddCtx) _rabadffcddStep1() {
	__ractx.v1 = openK(__ractx.v0)
	__ractx.v2 = []world.Op{{Kind: world.KindRedirect, Path: "a.txt",
		Content: []byte("one")}, {Kind: world.KindSplice, Path: "a.txt", Off: 999, Drop: 1, Content: []byte("x")}}
}
func (__ractx *_rabadffcddCtx) _rabadffcddCond3() bool {
	return __ractx.v3 == nil
}
func (__ractx *_rabadffcddCtx) _rabadffcddIfInit4() {
	_, __ractx.v3 = __ractx.v1.Apply(Meta{Actor: ActorModel}, __ractx.v2)
}
func (__ractx *_rabadffcddCtx) _rabadffcddStep6() {
	__ractx.v0.Fatal("an out-of-bounds splice should fail")
}
func (__ractx *_rabadffcddCtx) _rabadffcddThen5() {
	__ractx._rabadffcddStep6()
}
func (__ractx *_rabadffcddCtx) _rabadffcddIf2() {
	__ractx._rabadffcddIfInit4()
	if __ractx._rabadffcddCond3() {
		__ractx._rabadffcddThen5()
	}
}
func (__ractx *_rabadffcddCtx) _rabadffcddCond8() bool {
	return __ractx.v4 == nil
}
func (__ractx *_rabadffcddCtx) _rabadffcddIfInit9() {
	_, __ractx.v4 = __ractx.v1.World().ReadBytes("a.txt")
}
func (__ractx *_rabadffcddCtx) _rabadffcddStep11() {
	__ractx.v0.Fatal("a.txt must not exist after rollback")
}
func (__ractx *_rabadffcddCtx) _rabadffcddThen10() {
	__ractx._rabadffcddStep11()
}
func (__ractx *_rabadffcddCtx) _rabadffcddIf7() {
	__ractx._rabadffcddIfInit9()
	if __ractx._rabadffcddCond8() {
		__ractx._rabadffcddThen10()
	}
}
func (__ractx *_rabadffcddCtx) _rabadffcddStep12() {
	__ractx.v5, __ractx.v6 = __ractx.v1.Chain().Records()
}
func (__ractx *_rabadffcddCtx) _rabadffcddCond14() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rabadffcddCtx) _rabadffcddStep16() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rabadffcddCtx) _rabadffcddThen15() {
	__ractx._rabadffcddStep16()
}
func (__ractx *_rabadffcddCtx) _rabadffcddIf13() {
	if __ractx._rabadffcddCond14() {
		__ractx._rabadffcddThen15()
	}
}
func (__ractx *_rabadffcddCtx) _rabadffcddCond18() bool {
	return len(__ractx.v5) != 0
}
