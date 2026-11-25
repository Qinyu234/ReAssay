package world

import (
	"os"
	"testing"
)

func TestRecordsIgnoresPartialTrailingLine(t *testing.T) {
	__ractx := &_ra660d085Ctx{v0: t}
	defer func() {
		value := recover()
		_ra660d085RecoverReturn(value)
	}()
	defer func() {
		_ra660d085RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra660d085Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     Pair
	v5     int
	v6     error
	v7     *os.File
	v8     error
	v9     error
	v10    []Record
	v11    int64
	v12    error
	v13    error
	defers []func()
}

func (__ractx *_ra660d085Ctx) _ra660d085Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra660d085Ctx) _ra660d085Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra660d085Ctx) _ra660d085Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra660d085Ctx) _ra660d085Then4() {
	__ractx._ra660d085Step5()
}
func (__ractx *_ra660d085Ctx) _ra660d085If2() {
	if __ractx._ra660d085Cond3() {
		__ractx._ra660d085Then4()
	}
}
func (__ractx *_ra660d085Ctx) _ra660d085Step6() {
	__ractx.v4 = Pair{Forward: Op{Kind: KindExtEffect,
		Path: "git push"}, Inverse: Op{Kind: KindExtEffectUndo, Path: "git push"}}
}
func (__ractx *_ra660d085Ctx) _ra660d085Init8() {
	__ractx.v5 = 0
}
func (__ractx *_ra660d085Ctx) _ra660d085Cond9() bool {
	return __ractx.v5 < 2
}
func (__ractx *_ra660d085Ctx) _ra660d085Cond12() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra660d085Ctx) _ra660d085IfInit13() {
	_, __ractx.v6 = __ractx.v2.Append("ext", []Pair{__ractx.v4})
}
func (__ractx *_ra660d085Ctx) _ra660d085Step15() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra660d085Ctx) _ra660d085Then14() {
	__ractx._ra660d085Step15()
}
func (__ractx *_ra660d085Ctx) _ra660d085If11() {
	__ractx._ra660d085IfInit13()
	if __ractx._ra660d085Cond12() {
		__ractx._ra660d085Then14()
	}
}
func (__ractx *_ra660d085Ctx) _ra660d085Loop10() {
	__ractx._ra660d085If11()
}
func (__ractx *_ra660d085Ctx) _ra660d085Post16() {
	__ractx.v5++
}
