package hlc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewMissingFileIsEmpty(t *testing.T) {
	__ractx := &_raaf22830eCtx{v0: t}
	defer func() {
		value := recover()
		_raaf22830eRecoverReturn(value)
	}()
	defer func() {
		_raaf22830eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raaf22830eCtx struct {
	v0     *testing.T
	v1     string
	v2     *Clock
	v3     error
	v4     Stamp
	v5     error
	defers []func()
}

func (__ractx *_raaf22830eCtx) _raaf22830eStep1() {
	__ractx.v1 = filepath.Join(__ractx.v0.TempDir(), "absent.json")
	__ractx.v2, __ractx.v3 = New("node-x", __ractx.v1)
}
func (__ractx *_raaf22830eCtx) _raaf22830eCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raaf22830eCtx) _raaf22830eStep5() {
	__ractx.v0.Fatalf("New on a missing file should not fail: %v", __ractx.v3)
}
func (__ractx *_raaf22830eCtx) _raaf22830eThen4() {
	__ractx._raaf22830eStep5()
}
func (__ractx *_raaf22830eCtx) _raaf22830eIf2() {
	if __ractx._raaf22830eCond3() {
		__ractx._raaf22830eThen4()
	}
}
func (__ractx *_raaf22830eCtx) _raaf22830eCond7() bool {
	return __ractx.v4 != (Stamp{})
}
func (__ractx *_raaf22830eCtx) _raaf22830eIfInit8() {
	__ractx.v4 = __ractx.v2.Last()
}
func (__ractx *_raaf22830eCtx) _raaf22830eStep10() {
	__ractx.v0.Fatalf("empty clock Last() = %v, want zero value", __ractx.v4)
}
func (__ractx *_raaf22830eCtx) _raaf22830eThen9() {
	__ractx._raaf22830eStep10()
}
func (__ractx *_raaf22830eCtx) _raaf22830eIf6() {
	__ractx._raaf22830eIfInit8()
	if __ractx._raaf22830eCond7() {
		__ractx._raaf22830eThen9()
	}
}
func (__ractx *_raaf22830eCtx) _raaf22830eCond12() bool {
	return !os.IsNotExist(__ractx.v5)
}
func (__ractx *_raaf22830eCtx) _raaf22830eIfInit13() {
	_, __ractx.v5 = os.Stat(__ractx.v1)
}
func (__ractx *_raaf22830eCtx) _raaf22830eStep15() {
	__ractx.v0.Fatalf("New must not create the state file; Stat returned %v", __ractx.v5)
}
func (__ractx *_raaf22830eCtx) _raaf22830eThen14() {
	__ractx._raaf22830eStep15()
}
func (__ractx *_raaf22830eCtx) _raaf22830eIf11() {
	__ractx._raaf22830eIfInit13()
	if __ractx._raaf22830eCond12() {
		__ractx._raaf22830eThen14()
	}
}
func (__ractx *_raaf22830eCtx) execute() {
	__ractx._raaf22830eStep1()
	__ractx._raaf22830eIf2()
	__ractx._raaf22830eIf6()
	__ractx._raaf22830eIf11()
}

var _raaf22830eReturn = &struct{}{}

type _raaf22830eLoop struct {
	id        int
	breakLoop bool
}
