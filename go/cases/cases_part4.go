package cases

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func (__ractx *_ra3315f158Ctx) _ra3315f158IfInit14() {
	_, __ractx.v8 = os.Stat(filepath.Join(__ractx.v7, "case.json"))
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Step16() {
	__ractx.v5 = append(__ractx.v5, __ractx.v7)
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Then15() {
	__ractx._ra3315f158Step16()
}
func (__ractx *_ra3315f158Ctx) _ra3315f158If12() {
	__ractx._ra3315f158IfInit14()
	if __ractx._ra3315f158Cond13() {
		__ractx._ra3315f158Then15()
		return
	} else {
		__ractx._ra3315f158Else17()
	}
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Cond19() bool {
	return !errors.Is(__ractx.v8, os.ErrNotExist)
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Then20() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("%s: inspect case.json: %w", __ractx.v7, __ractx.v8)
		panic(_ra3315f158Return)
	}
}
func (__ractx *_ra3315f158Ctx) _ra3315f158If18() {
	if __ractx._ra3315f158Cond19() {
		__ractx._ra3315f158Then20()
	}
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Else17() {
	__ractx._ra3315f158If18()
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Loop7() {
	__ractx._ra3315f158If8()
	__ractx._ra3315f158Step11()
	__ractx._ra3315f158If12()
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Range5() {
	__ractx._ra3315f158RangeValue6()
	for _, __ractx.v6 = range __ractx.t10 {
		if _ra3315f158RunLoop(1, func() {
			__ractx._ra3315f158Loop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Cond22() bool {
	return len(__ractx.v5) == 0
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Then23() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("no cases found under %s", __ractx.v0)
		panic(_ra3315f158Return)
	}
}
func (__ractx *_ra3315f158Ctx) _ra3315f158If21() {
	if __ractx._ra3315f158Cond22() {
		__ractx._ra3315f158Then23()
	}
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Step24() {
	sort.Strings(__ractx.v5)
}
func (__ractx *_ra3315f158Ctx) execute() {
	__ractx._ra3315f158Step1()
	__ractx._ra3315f158If2()
	{
		__ractx.v5 = *new([]string)
	}
	__ractx._ra3315f158Range5()
	__ractx._ra3315f158If21()
	__ractx._ra3315f158Step24()
	{
		__ractx.t1, __ractx.t2 = __ractx.v5, nil
		panic(_ra3315f158Return)
	}
}

var _ra3315f158Return = &struct{}{}

type _ra3315f158Loop struct {
	id        int
	breakLoop bool
}

func _ra3315f158RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
