package executor

import (
	"go/parser"
	"go/token"
	"strconv"
)

func (__ractx *_ra7b577479Ctx) _ra7b577479Then13() {
	panic(_ra7b577479Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra7b577479Ctx) _ra7b577479If11() {
	if __ractx._ra7b577479Cond12() {
		__ractx._ra7b577479Then13()
	}
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Step14() {
	__ractx.v6, __ractx.v7 = parser.ParseFile(token.NewFileSet(), __ractx.v5, nil, parser.ImportsOnly)
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Cond16() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Step18() {
	__ractx.v0.Fatalf("parse %s: %v", __ractx.v5, __ractx.v7)
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Then17() {
	__ractx._ra7b577479Step18()
}
func (__ractx *_ra7b577479Ctx) _ra7b577479If15() {
	if __ractx._ra7b577479Cond16() {
		__ractx._ra7b577479Then17()
	}
}
func (__ractx *_ra7b577479Ctx) _ra7b577479RangeValue20() {
	__ractx.t13 = __ractx.v6.Imports
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Step22() {
	__ractx.v9, __ractx.v10 = strconv.Unquote(__ractx.v8.Path.Value)
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Cond24() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Step26() {
	__ractx.v0.Fatalf("parse import in %s: %v", __ractx.v5, __ractx.v10)
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Then25() {
	__ractx._ra7b577479Step26()
}
func (__ractx *_ra7b577479Ctx) _ra7b577479If23() {
	if __ractx._ra7b577479Cond24() {
		__ractx._ra7b577479Then25()
	}
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Cond28() bool {
	return __ractx.v1[__ractx.v9]
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Step30() {
	__ractx.v0.Fatalf("%s must not import %s: the executor must not write sessions", __ractx.v5, __ractx.v9)
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Then29() {
	__ractx._ra7b577479Step30()
}
func (__ractx *_ra7b577479Ctx) _ra7b577479If27() {
	if __ractx._ra7b577479Cond28() {
		__ractx._ra7b577479Then29()
	}
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Loop21() {
	__ractx._ra7b577479Step22()
	__ractx._ra7b577479If23()
	__ractx._ra7b577479If27()
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Range19() {
	__ractx._ra7b577479RangeValue20()
	for _, __ractx.v8 = range __ractx.t13 {
		if _ra7b577479RunLoop(2, func() {
			__ractx._ra7b577479Loop21()
		}) {
			return
		}
	}
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Loop9() {
	__ractx._ra7b577479Step10()
	__ractx._ra7b577479If11()
	__ractx._ra7b577479Step14()
	__ractx._ra7b577479If15()
	__ractx._ra7b577479Range19()
}
