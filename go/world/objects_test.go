package world

import (
	"errors"
	"os"
	"testing"
)

func TestObjectStoreRejectsTamperedBlob(t *testing.T) {
	__ractx := &_rab78567fbCtx{v0: t}
	defer func() {
		value := recover()
		_rab78567fbRecoverReturn(value)
	}()
	defer func() {
		_rab78567fbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab78567fbCtx struct {
	v0     *testing.T
	v1     *World
	v2     string
	v3     error
	v4     error
	v5     []byte
	v6     bool
	defers []func()
}

func (__ractx *_rab78567fbCtx) _rab78567fbStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = __ractx.v1.objects.put([]byte("original\n"))
}
func (__ractx *_rab78567fbCtx) _rab78567fbCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab78567fbCtx) _rab78567fbStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab78567fbCtx) _rab78567fbThen4() {
	__ractx._rab78567fbStep5()
}
func (__ractx *_rab78567fbCtx) _rab78567fbIf2() {
	if __ractx._rab78567fbCond3() {
		__ractx._rab78567fbThen4()
	}
}
func (__ractx *_rab78567fbCtx) _rab78567fbCond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rab78567fbCtx) _rab78567fbIfInit8() {
	__ractx.v4 = os.WriteFile(__ractx.v1.objects.blobPath(__ractx.v2), []byte("forged\n"), 0o644)
}
func (__ractx *_rab78567fbCtx) _rab78567fbStep10() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rab78567fbCtx) _rab78567fbThen9() {
	__ractx._rab78567fbStep10()
}
func (__ractx *_rab78567fbCtx) _rab78567fbIf6() {
	__ractx._rab78567fbIfInit8()
	if __ractx._rab78567fbCond7() {
		__ractx._rab78567fbThen9()
	}
}
func (__ractx *_rab78567fbCtx) _rab78567fbStep11() {
	__ractx.v5, __ractx.v6, __ractx.v3 = __ractx.v1.objects.get(__ractx.v2)
}
func (__ractx *_rab78567fbCtx) _rab78567fbCond13() bool {
	return !errors.Is(__ractx.v3, (ErrBlobCorrupt{Digest: __ractx.v2}))
}
func (__ractx *_rab78567fbCtx) _rab78567fbStep15() {
	__ractx.v0.Fatalf("get = (%q, %v, %v), want ErrBlobCorrupt", __ractx.v5, __ractx.v6, __ractx.v3)
}
func (__ractx *_rab78567fbCtx) _rab78567fbThen14() {
	__ractx._rab78567fbStep15()
}
func (__ractx *_rab78567fbCtx) _rab78567fbIf12() {
	if __ractx._rab78567fbCond13() {
		__ractx._rab78567fbThen14()
	}
}
func (__ractx *_rab78567fbCtx) _rab78567fbCond17() bool {
	return __ractx.v6 || __ractx.v5 != nil
}
func (__ractx *_rab78567fbCtx) _rab78567fbStep19() {
	__ractx.v0.Fatalf("tampered bytes should not be returned: %q", __ractx.v5)
}
func (__ractx *_rab78567fbCtx) _rab78567fbThen18() {
	__ractx._rab78567fbStep19()
}
