package world

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reassay/hlc"
	"testing"
)

func boundaryClock(t *testing.T, node string, wall int64, lastCounter uint32) (result1 *hlc.Clock) {
	__ractx := &_rad37b2396Ctx{v0: t, v1: node, v2: wall, v3: lastCounter}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_rad37b2396RecoverReturn(value)
	}()
	defer func() {
		_rad37b2396RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad37b2396Ctx struct {
	v0     *testing.T
	v1     string
	v2     int64
	v3     uint32
	t4     *hlc.Clock
	v5     string
	v6     []byte
	v7     error
	v8     error
	v9     *hlc.Clock
	defers []func()
}

func (__ractx *_rad37b2396Ctx) _rad37b2396Step1() {
	__ractx.v0.Helper()
	__ractx.v5 = filepath.Join(__ractx.v0.TempDir(), "clock.json")
	__ractx.v6, __ractx.v7 = json.Marshal(map[string]any{"wall": __ractx.v2,
		"counter": __ractx.v3, "node": "persisted-node"})
}
func (__ractx *_rad37b2396Ctx) _rad37b2396Cond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rad37b2396Ctx) _rad37b2396Step5() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_rad37b2396Ctx) _rad37b2396Then4() {
	__ractx._rad37b2396Step5()
}
func (__ractx *_rad37b2396Ctx) _rad37b2396If2() {
	if __ractx._rad37b2396Cond3() {
		__ractx._rad37b2396Then4()
	}
}
func (__ractx *_rad37b2396Ctx) _rad37b2396Cond7() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rad37b2396Ctx) _rad37b2396IfInit8() {
	__ractx.v8 = os.WriteFile(__ractx.v5, __ractx.v6, 0o644)
}
func (__ractx *_rad37b2396Ctx) _rad37b2396Step10() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_rad37b2396Ctx) _rad37b2396Then9() {
	__ractx._rad37b2396Step10()
}
func (__ractx *_rad37b2396Ctx) _rad37b2396If6() {
	__ractx._rad37b2396IfInit8()
	if __ractx._rad37b2396Cond7() {
		__ractx._rad37b2396Then9()
	}
}
func (__ractx *_rad37b2396Ctx) _rad37b2396Step11() {
	__ractx.v9, __ractx.v7 = hlc.New(__ractx.v1, __ractx.v5)
}
func (__ractx *_rad37b2396Ctx) _rad37b2396Cond13() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rad37b2396Ctx) _rad37b2396Step15() {
	__ractx.v0.Fatalf("hlc.New: %v", __ractx.v7)
}
func (__ractx *_rad37b2396Ctx) _rad37b2396Then14() {
	__ractx._rad37b2396Step15()
}
func (__ractx *_rad37b2396Ctx) _rad37b2396If12() {
	if __ractx._rad37b2396Cond13() {
		__ractx._rad37b2396Then14()
	}
}
