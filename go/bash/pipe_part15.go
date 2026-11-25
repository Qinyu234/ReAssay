package bash

import (
	"errors"
	"strconv"
	"strings"
)

type _raf4dcfcb1Ctx struct {
	v0     string
	t1     []int
	t2     error
	v3     []int
	v4     string
	v5     int
	v6     error
	defers []func()
	t8     []string
}

func (__ractx *_raf4dcfcb1Ctx) _raf4dcfcb1RangeValue2() {
	__ractx.t8 = strings.Split(__ractx.v0, ",")
}
func (__ractx *_raf4dcfcb1Ctx) _raf4dcfcb1Step4() {
	__ractx.v5, __ractx.v6 = strconv.Atoi(__ractx.v4)
}
func (__ractx *_raf4dcfcb1Ctx) _raf4dcfcb1Cond6() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raf4dcfcb1Ctx) _raf4dcfcb1Then7() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("cut -f takes comma-separated numbers")
		panic(_raf4dcfcb1Return)
	}
}
func (__ractx *_raf4dcfcb1Ctx) _raf4dcfcb1If5() {
	if __ractx._raf4dcfcb1Cond6() {
		__ractx._raf4dcfcb1Then7()
	}
}
func (__ractx *_raf4dcfcb1Ctx) _raf4dcfcb1Cond9() bool {
	return __ractx.v5 < 1
}
func (__ractx *_raf4dcfcb1Ctx) _raf4dcfcb1Then10() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("cut fields are 1-based")
		panic(_raf4dcfcb1Return)
	}
}
func (__ractx *_raf4dcfcb1Ctx) _raf4dcfcb1If8() {
	if __ractx._raf4dcfcb1Cond9() {
		__ractx._raf4dcfcb1Then10()
	}
}
func (__ractx *_raf4dcfcb1Ctx) _raf4dcfcb1Step11() {
	__ractx.v3 = append(__ractx.v3, __ractx.v5)
}
func (__ractx *_raf4dcfcb1Ctx) _raf4dcfcb1Loop3() {
	__ractx._raf4dcfcb1Step4()
	__ractx._raf4dcfcb1If5()
	__ractx._raf4dcfcb1If8()
	__ractx._raf4dcfcb1Step11()
}
func (__ractx *_raf4dcfcb1Ctx) _raf4dcfcb1Range1() {
	__ractx._raf4dcfcb1RangeValue2()
	for _, __ractx.v4 = range __ractx.t8 {
		if _raf4dcfcb1RunLoop(1, func() {
			__ractx._raf4dcfcb1Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_raf4dcfcb1Ctx) execute() {
	{
		__ractx.v3 = *new([]int)
	}
	__ractx._raf4dcfcb1Range1()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_raf4dcfcb1Return)
	}
}

var _raf4dcfcb1Return = &struct{}{}

type _raf4dcfcb1Loop struct {
	id        int
	breakLoop bool
}

func _raf4dcfcb1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
