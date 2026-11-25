package kernel

import (
	"os"
	"reassay/world"
	"testing"
)

func TestReconcileRecordsExternalSplice(t *testing.T) {
	__ractx := &_ra1a46dc6dCtx{v0: t}
	defer func() {
		value := recover()
		_ra1a46dc6dRecoverReturn(value)
	}()
	defer func() {
		_ra1a46dc6dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1a46dc6dCtx struct {
	v0     *testing.T
	v1     *K
	v2     []byte
	v3     error
	v4     error
	v5     []byte
	v6     error
	v7     SyncReceipt
	v8     error
	v9     []world.Record
	v10    world.Record
	v11    world.Kind
	v12    error
	v13    string
	defers []func()
}

func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep1() {
	__ractx.v1 = openK(__ractx.v0)
	__ractx.v2 = []byte("hello world\n")
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIfInit4() {
	_, __ractx.v3 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", __ractx.v2, "")
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dThen5() {
	__ractx._ra1a46dc6dStep6()
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIf2() {
	__ractx._ra1a46dc6dIfInit4()
	if __ractx._ra1a46dc6dCond3() {
		__ractx._ra1a46dc6dThen5()
	}
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dCond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIfInit9() {
	_, __ractx.v4 = __ractx.v1.Reconcile(Meta{Actor: ActorExternal})
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dThen10() {
	__ractx._ra1a46dc6dStep11()
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIf7() {
	__ractx._ra1a46dc6dIfInit9()
	if __ractx._ra1a46dc6dCond8() {
		__ractx._ra1a46dc6dThen10()
	}
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep12() {
	__ractx.v5 = []byte("hello brave world\n")
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dCond14() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIfInit15() {
	__ractx.v6 = os.WriteFile(hostPath(__ractx.v1, "a.txt"), __ractx.v5, 0o644)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep17() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dThen16() {
	__ractx._ra1a46dc6dStep17()
}
