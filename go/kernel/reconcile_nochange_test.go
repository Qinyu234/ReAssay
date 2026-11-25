package kernel

import "testing"

func TestReconcileNoChangeWritesNoRecord(t *testing.T) {
	__ractx := &_ra40cc0063Ctx{v0: t}
	defer func() {
		value := recover()
		_ra40cc0063RecoverReturn(value)
	}()
	defer func() {
		_ra40cc0063RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra40cc0063Ctx struct {
	v0     *testing.T
	v1     *K
	v2     error
	v3     error
	v4     int64
	v5     error
	v6     SyncReceipt
	v7     int64
	defers []func()
}

func (__ractx *_ra40cc0063Ctx) _ra40cc0063Step1() {
	__ractx.v1 = openK(__ractx.v0)
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063IfInit4() {
	_, __ractx.v2 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("same"), "")
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Then5() {
	__ractx._ra40cc0063Step6()
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063If2() {
	__ractx._ra40cc0063IfInit4()
	if __ractx._ra40cc0063Cond3() {
		__ractx._ra40cc0063Then5()
	}
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063IfInit9() {
	_, __ractx.v3 = __ractx.v1.Reconcile(Meta{Actor: ActorExternal})
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Then10() {
	__ractx._ra40cc0063Step11()
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063If7() {
	__ractx._ra40cc0063IfInit9()
	if __ractx._ra40cc0063Cond8() {
		__ractx._ra40cc0063Then10()
	}
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Step12() {
	__ractx.v4, __ractx.v5 = __ractx.v1.Chain().Head()
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Cond14() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Then15() {
	__ractx._ra40cc0063Step16()
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063If13() {
	if __ractx._ra40cc0063Cond14() {
		__ractx._ra40cc0063Then15()
	}
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Step17() {
	__ractx.v6, __ractx.v5 = __ractx.v1.Reconcile(Meta{Actor: ActorExternal})
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Cond19() bool {
	return __ractx.v5 != nil
}
