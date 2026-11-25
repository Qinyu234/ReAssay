package kernel

import "testing"

func TestSaveRecreatesDeletedPath(t *testing.T) {
	__ractx := &_ra800222dfCtx{v0: t}
	defer func() {
		value := recover()
		_ra800222dfRecoverReturn(value)
	}()
	defer func() {
		_ra800222dfRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra800222dfCtx struct {
	v0     *testing.T
	v1     *K
	v2     error
	v3     error
	v4     error
	v5     string
	defers []func()
}

func (__ractx *_ra800222dfCtx) _ra800222dfStep1() {
	__ractx.v1 = openK(__ractx.v0)
}
func (__ractx *_ra800222dfCtx) _ra800222dfCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra800222dfCtx) _ra800222dfIfInit4() {
	_, __ractx.v2 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("old"), "")
}
func (__ractx *_ra800222dfCtx) _ra800222dfStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra800222dfCtx) _ra800222dfThen5() {
	__ractx._ra800222dfStep6()
}
func (__ractx *_ra800222dfCtx) _ra800222dfIf2() {
	__ractx._ra800222dfIfInit4()
	if __ractx._ra800222dfCond3() {
		__ractx._ra800222dfThen5()
	}
}
func (__ractx *_ra800222dfCtx) _ra800222dfCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra800222dfCtx) _ra800222dfIfInit9() {
	_, __ractx.v3 = __ractx.v1.DeleteFile(Meta{Actor: ActorHuman}, "a.txt")
}
func (__ractx *_ra800222dfCtx) _ra800222dfStep11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra800222dfCtx) _ra800222dfThen10() {
	__ractx._ra800222dfStep11()
}
func (__ractx *_ra800222dfCtx) _ra800222dfIf7() {
	__ractx._ra800222dfIfInit9()
	if __ractx._ra800222dfCond8() {
		__ractx._ra800222dfThen10()
	}
}
func (__ractx *_ra800222dfCtx) _ra800222dfCond13() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra800222dfCtx) _ra800222dfIfInit14() {
	_, __ractx.v4 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("new"), "")
}
func (__ractx *_ra800222dfCtx) _ra800222dfStep16() {
	__ractx.v0.Fatalf("recreate after deletion: %v", __ractx.v4)
}
func (__ractx *_ra800222dfCtx) _ra800222dfThen15() {
	__ractx._ra800222dfStep16()
}
func (__ractx *_ra800222dfCtx) _ra800222dfIf12() {
	__ractx._ra800222dfIfInit14()
	if __ractx._ra800222dfCond13() {
		__ractx._ra800222dfThen15()
	}
}
func (__ractx *_ra800222dfCtx) _ra800222dfCond18() bool {
	return __ractx.v5 != "new"
}
func (__ractx *_ra800222dfCtx) _ra800222dfIfInit19() {
	__ractx.v5 = mustRead(__ractx.v0, __ractx.v1, "a.txt")
}
