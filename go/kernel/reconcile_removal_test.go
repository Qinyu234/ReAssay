package kernel

import (
	"os"
	"reassay/world"
	"testing"
)

func TestReconcileRecordsRemoval(t *testing.T) {
	__ractx := &_raf6544002Ctx{v0: t}
	defer func() {
		value := recover()
		_raf6544002RecoverReturn(value)
	}()
	defer func() {
		_raf6544002RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf6544002Ctx struct {
	v0     *testing.T
	v1     *K
	v2     []byte
	v3     error
	v4     error
	v5     error
	v6     SyncReceipt
	v7     error
	v8     []world.Record
	v9     world.Record
	v10    world.Kind
	v11    bool
	v12    error
	v13    error
	v14    string
	defers []func()
}

func (__ractx *_raf6544002Ctx) _raf6544002Step1() {
	__ractx.v1 = openK(__ractx.v0)
	__ractx.v2 = []byte("keep me\n")
}
func (__ractx *_raf6544002Ctx) _raf6544002Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raf6544002Ctx) _raf6544002IfInit4() {
	_, __ractx.v3 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", __ractx.v2, "")
}
func (__ractx *_raf6544002Ctx) _raf6544002Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raf6544002Ctx) _raf6544002Then5() {
	__ractx._raf6544002Step6()
}
func (__ractx *_raf6544002Ctx) _raf6544002If2() {
	__ractx._raf6544002IfInit4()
	if __ractx._raf6544002Cond3() {
		__ractx._raf6544002Then5()
	}
}
func (__ractx *_raf6544002Ctx) _raf6544002Cond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raf6544002Ctx) _raf6544002IfInit9() {
	_, __ractx.v4 = __ractx.v1.Reconcile(Meta{Actor: ActorExternal})
}
func (__ractx *_raf6544002Ctx) _raf6544002Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_raf6544002Ctx) _raf6544002Then10() {
	__ractx._raf6544002Step11()
}
func (__ractx *_raf6544002Ctx) _raf6544002If7() {
	__ractx._raf6544002IfInit9()
	if __ractx._raf6544002Cond8() {
		__ractx._raf6544002Then10()
	}
}
func (__ractx *_raf6544002Ctx) _raf6544002Cond13() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raf6544002Ctx) _raf6544002IfInit14() {
	__ractx.v5 = os.Remove(hostPath(__ractx.v1, "a.txt"))
}
func (__ractx *_raf6544002Ctx) _raf6544002Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_raf6544002Ctx) _raf6544002Then15() {
	__ractx._raf6544002Step16()
}
func (__ractx *_raf6544002Ctx) _raf6544002If12() {
	__ractx._raf6544002IfInit14()
	if __ractx._raf6544002Cond13() {
		__ractx._raf6544002Then15()
	}
}
