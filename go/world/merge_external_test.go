package world

import "testing"

func TestMergeExternalDoesNotRewriteFiles(t *testing.T) {
	__ractx := &_rad6b45c5aCtx{v0: t}
	defer func() {
		value := recover()
		_rad6b45c5aRecoverReturn(value)
	}()
	defer func() {
		_rad6b45c5aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad6b45c5aCtx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     *Snapshot
	v5     error
	v6     error
	v7     error
	v8     error
	v9     *Snapshot
	v10    map[string][]byte
	v11    error
	v12    map[string][]byte
	defers []func()
}

func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("a.txt", []byte("aaa"))
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aThen5() {
	__ractx._rad6b45c5aStep6()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIf2() {
	__ractx._rad6b45c5aIfInit4()
	if __ractx._rad6b45c5aCond3() {
		__ractx._rad6b45c5aThen5()
	}
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIfInit9() {
	__ractx.v3 = __ractx.v1.WriteBytes("b.txt", []byte("bbb"))
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aThen10() {
	__ractx._rad6b45c5aStep11()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIf7() {
	__ractx._rad6b45c5aIfInit9()
	if __ractx._rad6b45c5aCond8() {
		__ractx._rad6b45c5aThen10()
	}
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep12() {
	__ractx.v4, __ractx.v5 = __ractx.v1.Capture()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aCond14() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aThen15() {
	__ractx._rad6b45c5aStep16()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIf13() {
	if __ractx._rad6b45c5aCond14() {
		__ractx._rad6b45c5aThen15()
	}
}
