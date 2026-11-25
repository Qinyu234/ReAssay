package bash

import "errors"

func parseCutFilter(args []string) (result1 stage, result2 error) {
	__ractx := &_ra3377a2e9Ctx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra3377a2e9RecoverReturn(value)
	}()
	defer func() {
		_ra3377a2e9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3377a2e9Ctx struct {
	v0     []string
	t1     stage
	t2     error
	v3     stage
	v4     int
	v5     string
	v6     []int
	v7     error
	defers []func()
	t9     string
}

func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Step1() {
	__ractx.v3 = stage{verb: "cut"}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Init3() {
	__ractx.v4 = 0
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Cond4() bool {
	return __ractx.v4 < len(__ractx.v0)
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Step6() {
	__ractx.v5 = __ractx.v0[__ractx.v4]
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Case8() bool {
	return __ractx.t9 == "-d"
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Step10() {
	__ractx.v4++
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Cond12() bool {
	return __ractx.v4 >= len(__ractx.v0)
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Then13() {
	{
		__ractx.t1, __ractx.t2 = stage{}, errors.New("cut -d needs a delimiter")
		panic(_ra3377a2e9Return)
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9If11() {
	if __ractx._ra3377a2e9Cond12() {
		__ractx._ra3377a2e9Then13()
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Cond15() bool {
	return len([]rune(__ractx.v0[__ractx.v4])) != 1
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Then16() {
	{
		__ractx.t1, __ractx.t2 = stage{}, errors.New("cut -d takes a single character")
		panic(_ra3377a2e9Return)
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9If14() {
	if __ractx._ra3377a2e9Cond15() {
		__ractx._ra3377a2e9Then16()
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Step17() {
	__ractx.v3.delim = __ractx.v0[__ractx.v4]
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9CaseBody9() {
	__ractx._ra3377a2e9Step10()
	__ractx._ra3377a2e9If11()
	__ractx._ra3377a2e9If14()
	__ractx._ra3377a2e9Step17()
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Case18() bool {
	return __ractx.t9 == "-f"
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Step20() {
	__ractx.v4++
}
