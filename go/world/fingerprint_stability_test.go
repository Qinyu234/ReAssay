package world

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFingerprintIsStable(t *testing.T) {
	w := tempWorld(t)
	baselineState(t, w)
	first := fingerprintNow(t, w)
	if _, err := w.List(); err != nil {
		t.Fatal(err)
	}
	second := fingerprintNow(t, w)
	if first != second {
		t.Fatalf("two scans disagree: %s != %s", first, second)
	}
}
func TestFingerprintFailsWhenStateIsGone(t *testing.T) {
	w := tempWorld(t)
	if err := os.RemoveAll(w.State()); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Fingerprint(); err == nil {
		t.Fatal("state directory removed but Fingerprint succeeded")
	}
}
func TestFingerprintSeesEmptyDirectory(t *testing.T) {
	__ractx := &_rae26cac2aCtx{v0: t}
	defer func() {
		value := recover()
		_rae26cac2aRecoverReturn(value)
	}()
	defer func() {
		_rae26cac2aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae26cac2aCtx struct {
	v0     *testing.T
	v1     *World
	v2     string
	v3     error
	v4     string
	v5     error
	v6     string
	defers []func()
}

func (__ractx *_rae26cac2aCtx) _rae26cac2aStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	baselineState(__ractx.v0, __ractx.v1)
	__ractx.v2 = filepath.Join(__ractx.v1.State(), "empty")
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aIfInit4() {
	__ractx.v3 = os.Mkdir(__ractx.v2, 0o755)
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aStep6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aThen5() {
	__ractx._rae26cac2aStep6()
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aIf2() {
	__ractx._rae26cac2aIfInit4()
	if __ractx._rae26cac2aCond3() {
		__ractx._rae26cac2aThen5()
	}
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aStep7() {
	__ractx.v4 = fingerprintNow(__ractx.v0, __ractx.v1)
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aCond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aIfInit10() {
	__ractx.v5 = os.Remove(__ractx.v2)
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aStep12() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aThen11() {
	__ractx._rae26cac2aStep12()
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aIf8() {
	__ractx._rae26cac2aIfInit10()
	if __ractx._rae26cac2aCond9() {
		__ractx._rae26cac2aThen11()
	}
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aCond14() bool {
	return __ractx.v6 == __ractx.v4
}
