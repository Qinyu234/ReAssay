package configuration

import "fmt"

func (__ractx *_rad6270603Ctx) _rad6270603Then38() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("configuration: corrupt store: %w", __ractx.v13)
		panic(_rad6270603Return)
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603If35() {
	__ractx._rad6270603IfInit37()
	if __ractx._rad6270603Cond36() {
		__ractx._rad6270603Then38()
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603Step39() {
	__ractx.v10[__ractx.v11] = __ractx.v12
}
func (__ractx *_rad6270603Ctx) _rad6270603Loop30() {
	__ractx._rad6270603If31()
	__ractx._rad6270603Step34()
	__ractx._rad6270603If35()
	__ractx._rad6270603Step39()
}
func (__ractx *_rad6270603Ctx) _rad6270603Range28() {
	__ractx._rad6270603RangeValue29()
	for __ractx.v11, __ractx.v12 = range __ractx.t17 {
		if _rad6270603RunLoop(2, func() {
			__ractx._rad6270603Loop30()
		}) {
			return
		}
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603Step40() {
	__ractx.v14 = &configurationRecord{Configuration: __ractx.v7.Configuration, Revisions: __ractx.v10}
	__ractx.v3[__ractx.v7.ID] = __ractx.v14
}
func (__ractx *_rad6270603Ctx) _rad6270603Loop12() {
	__ractx._rad6270603If13()
	__ractx._rad6270603If16()
	__ractx._rad6270603If20()
	__ractx._rad6270603If24()
	__ractx._rad6270603Step27()
	__ractx._rad6270603Range28()
	__ractx._rad6270603Step40()
}
func (__ractx *_rad6270603Ctx) _rad6270603Range10() {
	__ractx._rad6270603RangeValue11()
	for _, __ractx.v7 = range __ractx.t16 {
		if _rad6270603RunLoop(1, func() {
			__ractx._rad6270603Loop12()
		}) {
			return
		}
	}
}
func (__ractx *_rad6270603Ctx) execute() {
	__ractx._rad6270603Step1()
	__ractx._rad6270603If2()
	{
		__ractx.v5 = *new(storeFile)
	}
	__ractx._rad6270603If6()
	__ractx._rad6270603Range10()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_rad6270603Return)
	}
}

var _rad6270603Return = &struct{}{}

type _rad6270603Loop struct {
	id        int
	breakLoop bool
}

func _rad6270603RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad6270603RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad6270603Return {
		panic(value)
	}
}
func _rad6270603RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad6270603RecoverLoop(id, recover())
	}()
	fn()
	return
}
