package kernel

import (
	"reassay/world"
	"testing"
)

func TestReconcileCreatesBaselineOnly(t *testing.T) {
	__ractx := &_raecef5c2aCtx{v0: t}
	defer func() {
		value := recover()
		_raecef5c2aRecoverReturn(value)
	}()
	defer func() {
		_raecef5c2aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raecef5c2aCtx struct {
	v0     *testing.T
	v1     *K
	v2     error
	v3     SyncReceipt
	v4     error
	v5     []world.Record
	defers []func()
}

func (__ractx *_raecef5c2aCtx) _raecef5c2aStep1() {
	__ractx.v1 = openK(__ractx.v0)
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aIfInit4() {
	_, __ractx.v2 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v1"), "")
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aThen5() {
	__ractx._raecef5c2aStep6()
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aIf2() {
	__ractx._raecef5c2aIfInit4()
	if __ractx._raecef5c2aCond3() {
		__ractx._raecef5c2aThen5()
	}
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aStep7() {
	__ractx.v3, __ractx.v4 = __ractx.v1.Reconcile(Meta{Actor: ActorExternal})
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aCond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aStep11() {
	__ractx.v0.Fatalf("Reconcile: %v", __ractx.v4)
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aThen10() {
	__ractx._raecef5c2aStep11()
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aIf8() {
	if __ractx._raecef5c2aCond9() {
		__ractx._raecef5c2aThen10()
	}
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aCond13() bool {
	return !__ractx.v3.Created
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aStep15() {
	__ractx.v0.Fatal("the first reconcile should create a baseline")
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aThen14() {
	__ractx._raecef5c2aStep15()
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aIf12() {
	if __ractx._raecef5c2aCond13() {
		__ractx._raecef5c2aThen14()
	}
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aCond17() bool {
	return __ractx.v3.Seq != 0 || __ractx.v3.Pairs != 0
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aStep19() {
	__ractx.v0.Fatalf("creating a baseline must not write the chain: seq=%d pairs=%d", __ractx.v3.Seq, __ractx.v3.Pairs)
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aThen18() {
	__ractx._raecef5c2aStep19()
}
