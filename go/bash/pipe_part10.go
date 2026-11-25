package bash

import "fmt"

func _ra58cc867aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseSortFilter(args []string) (result1 stage, result2 error) {
	__ractx := &_rab0de7f09Ctx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rab0de7f09RecoverReturn(value)
	}()
	defer func() {
		_rab0de7f09RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab0de7f09Ctx struct {
	v0     []string
	t1     stage
	t2     error
	v3     stage
	v4     string
	defers []func()
	t6     []string
	t7     string
}

func (__ractx *_rab0de7f09Ctx) _rab0de7f09Step1() {
	__ractx.v3 = stage{verb: "sort"}
}
func (__ractx *_rab0de7f09Ctx) _rab0de7f09RangeValue3() {
	__ractx.t6 = __ractx.v0
}
func (__ractx *_rab0de7f09Ctx) _rab0de7f09Case6() bool {
	return __ractx.t7 == "-n"
}
func (__ractx *_rab0de7f09Ctx) _rab0de7f09Step8() {
	__ractx.v3.ordered = true
}
func (__ractx *_rab0de7f09Ctx) _rab0de7f09CaseBody7() {
	__ractx._rab0de7f09Step8()
}
func (__ractx *_rab0de7f09Ctx) _rab0de7f09Case9() bool {
	return __ractx.t7 == "-r"
}
func (__ractx *_rab0de7f09Ctx) _rab0de7f09Step11() {
	__ractx.v3.reverse = true
}
func (__ractx *_rab0de7f09Ctx) _rab0de7f09CaseBody10() {
	__ractx._rab0de7f09Step11()
}
func (__ractx *_rab0de7f09Ctx) _rab0de7f09SwitchDefault12() {
	{
		__ractx.t1, __ractx.t2 = stage{}, fmt.Errorf("sort flag not supported: %s", __ractx.v4)
		panic(_rab0de7f09Return)
	}
}
func (__ractx *_rab0de7f09Ctx) _rab0de7f09Case13() {
	if __ractx._rab0de7f09Case9() {
		__ractx._rab0de7f09CaseBody10()
		return
	} else {
		__ractx._rab0de7f09SwitchDefault12()
	}
}
func (__ractx *_rab0de7f09Ctx) _rab0de7f09Case14() {
	if __ractx._rab0de7f09Case6() {
		__ractx._rab0de7f09CaseBody7()
		return
	} else {
		__ractx._rab0de7f09Case13()
	}
}
func (__ractx *_rab0de7f09Ctx) _rab0de7f09Switch5() {
	__ractx.t7 = __ractx.v4
	__ractx._rab0de7f09Case14()
}
func (__ractx *_rab0de7f09Ctx) _rab0de7f09Loop4() {
	__ractx._rab0de7f09Switch5()
}
