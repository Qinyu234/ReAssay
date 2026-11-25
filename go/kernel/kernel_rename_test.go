package kernel

import (
	"reassay/world"
	"testing"
)

func TestRenameFileAppendsReversibleRecord(t *testing.T) {
	__ractx := &_rab144687eCtx{v0: t}
	defer func() {
		value := recover()
		_rab144687eRecoverReturn(value)
	}()
	defer func() {
		_rab144687eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab144687eCtx struct {
	v0     *testing.T
	v1     *K
	v2     error
	v3     Receipt
	v4     error
	v5     string
	v6     bool
	v7     error
	v8     []world.Record
	v9     world.Pair
	v10    error
	v11    string
	defers []func()
}

func (__ractx *_rab144687eCtx) _rab144687eStep1() {
	__ractx.v1 = openK(__ractx.v0)
}
func (__ractx *_rab144687eCtx) _rab144687eCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rab144687eCtx) _rab144687eIfInit4() {
	_, __ractx.v2 = __ractx.v1.Apply(Meta{Actor: ActorHuman},
		[]world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("hello")}})
}
func (__ractx *_rab144687eCtx) _rab144687eStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rab144687eCtx) _rab144687eThen5() {
	__ractx._rab144687eStep6()
}
func (__ractx *_rab144687eCtx) _rab144687eIf2() {
	__ractx._rab144687eIfInit4()
	if __ractx._rab144687eCond3() {
		__ractx._rab144687eThen5()
	}
}
func (__ractx *_rab144687eCtx) _rab144687eStep7() {
	__ractx.v3, __ractx.v4 = __ractx.v1.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "b.txt")
}
func (__ractx *_rab144687eCtx) _rab144687eCond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rab144687eCtx) _rab144687eStep11() {
	__ractx.v0.Fatalf("RenameFile: %v", __ractx.v4)
}
func (__ractx *_rab144687eCtx) _rab144687eThen10() {
	__ractx._rab144687eStep11()
}
func (__ractx *_rab144687eCtx) _rab144687eIf8() {
	if __ractx._rab144687eCond9() {
		__ractx._rab144687eThen10()
	}
}
func (__ractx *_rab144687eCtx) _rab144687eCond13() bool {
	return __ractx.v3.Seq != 2 || __ractx.v3.Hash == ""
}
func (__ractx *_rab144687eCtx) _rab144687eStep15() {
	__ractx.v0.Fatalf("incomplete receipt: %+v", __ractx.v3)
}
func (__ractx *_rab144687eCtx) _rab144687eThen14() {
	__ractx._rab144687eStep15()
}
func (__ractx *_rab144687eCtx) _rab144687eIf12() {
	if __ractx._rab144687eCond13() {
		__ractx._rab144687eThen14()
	}
}
func (__ractx *_rab144687eCtx) _rab144687eCond17() bool {
	return __ractx.v5 != "hello"
}
func (__ractx *_rab144687eCtx) _rab144687eIfInit18() {
	__ractx.v5 = mustRead(__ractx.v0, __ractx.v1, "b.txt")
}
