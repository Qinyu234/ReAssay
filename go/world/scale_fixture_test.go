package world

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const (
	defaultScaleFiles = 2000
	largeScaleFiles   = 20000
)

var scaleBody = bytes.Repeat([]byte("func scale() int { return 1 } // before-image\n"), 32)

func scalePath(index int) string {
	return fmt.Sprintf("dir-%02d/file-%05d.txt", index%100, index)
}
func scaleContent(index int) []byte {
	content := []byte(fmt.Sprintf("// file %05d\n", index))
	return append(content, scaleBody...)
}
func buildScaleWorld(t *testing.T, w *World, count int, shared []byte) {
	__ractx := &_rae5abc0beCtx{v0: t, v1: w, v2: count, v3: shared}
	defer func() {
		value := recover()
		_rae5abc0beRecoverReturn(value)
	}()
	defer func() {
		_rae5abc0beRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae5abc0beCtx struct {
	v0     *testing.T
	v1     *World
	v2     int
	v3     []byte
	v4     string
	v5     int
	v6     error
	v7     int
	v8     string
	v9     error
	v10    error
	defers []func()
}

func (__ractx *_rae5abc0beCtx) _rae5abc0beStep1() {
	__ractx.v0.Helper()
	__ractx.v4 = __ractx.v1.Root()
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beInit3() {
	__ractx.v5 = 0
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beCond4() bool {
	return __ractx.v5 < 100
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beCond7() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beIfInit8() {
	__ractx.v6 = os.MkdirAll(filepath.Join(__ractx.v4, fmt.Sprintf("dir-%02d", __ractx.v5)), 0o755)
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beStep10() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beThen9() {
	__ractx._rae5abc0beStep10()
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beIf6() {
	__ractx._rae5abc0beIfInit8()
	if __ractx._rae5abc0beCond7() {
		__ractx._rae5abc0beThen9()
	}
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beLoop5() {
	__ractx._rae5abc0beIf6()
}
func (__ractx *_rae5abc0beCtx) _rae5abc0bePost11() {
	__ractx.v5++
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beFor2() {
	__ractx._rae5abc0beInit3()
	for __ractx._rae5abc0beCond4() {
		if _rae5abc0beRunLoop(1, func() {
			__ractx._rae5abc0beLoop5()
		}) {
			return
		}
		__ractx._rae5abc0bePost11()
	}
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beInit13() {
	__ractx.v7 = 0
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beCond14() bool {
	return __ractx.v7 < __ractx.v2
}
