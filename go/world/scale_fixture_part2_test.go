package world

import (
	"os"
	"path/filepath"
)

func (__ractx *_rae5abc0beCtx) _rae5abc0beStep16() {
	__ractx.v8 = filepath.Join(__ractx.v4, filepath.FromSlash(scalePath(__ractx.v7)))
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beCond18() bool {
	return __ractx.v9 != nil
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beIfInit19() {
	__ractx.v9 = os.WriteFile(__ractx.v8, scaleContent(__ractx.v7), 0o644)
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beStep21() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beThen20() {
	__ractx._rae5abc0beStep21()
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beIf17() {
	__ractx._rae5abc0beIfInit19()
	if __ractx._rae5abc0beCond18() {
		__ractx._rae5abc0beThen20()
	}
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beLoop15() {
	__ractx._rae5abc0beStep16()
	__ractx._rae5abc0beIf17()
}
func (__ractx *_rae5abc0beCtx) _rae5abc0bePost22() {
	__ractx.v7++
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beFor12() {
	__ractx._rae5abc0beInit13()
	for __ractx._rae5abc0beCond14() {
		if _rae5abc0beRunLoop(2, func() {
			__ractx._rae5abc0beLoop15()
		}) {
			return
		}
		__ractx._rae5abc0bePost22()
	}
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beCond24() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beCond27() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beIfInit28() {
	__ractx.v10 = os.WriteFile(filepath.Join(__ractx.v4, "shared.txt"), __ractx.v3, 0o644)
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beStep30() {
	__ractx.v0.Fatal(__ractx.v10)
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beThen29() {
	__ractx._rae5abc0beStep30()
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beIf26() {
	__ractx._rae5abc0beIfInit28()
	if __ractx._rae5abc0beCond27() {
		__ractx._rae5abc0beThen29()
	}
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beThen25() {
	__ractx._rae5abc0beIf26()
}
func (__ractx *_rae5abc0beCtx) _rae5abc0beIf23() {
	if __ractx._rae5abc0beCond24() {
		__ractx._rae5abc0beThen25()
	}
}
func (__ractx *_rae5abc0beCtx) execute() {
	__ractx._rae5abc0beStep1()
	__ractx._rae5abc0beFor2()
	__ractx._rae5abc0beFor12()
	__ractx._rae5abc0beIf23()
}

var _rae5abc0beReturn = &struct{}{}

type _rae5abc0beLoop struct {
	id        int
	breakLoop bool
}

func _rae5abc0beRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
