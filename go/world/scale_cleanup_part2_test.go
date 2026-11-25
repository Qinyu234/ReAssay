package world

import (
	"os"
	"sync"
)

func (__ractx *_rab182c135Ctx) _rab182c135Step18() {
	__ractx.v4 <- os.Remove(__ractx.v7)
}
func (__ractx *_rab182c135Ctx) _rab182c135Loop11() {
	__ractx._rab182c135Step12()
	__ractx._rab182c135If13()
	__ractx._rab182c135Step18()
}
func (__ractx *_rab182c135Ctx) _rab182c135Range9() {
	__ractx._rab182c135RangeValue10()
	for _, __ractx.v6 = range __ractx.t10 {
		if _rab182c135RunLoop(1, func() {
			__ractx._rab182c135Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_rab182c135Ctx) _rab182c135Step19() {
	__ractx.v5.Wait()
	close(__ractx.v4)
}
func (__ractx *_rab182c135Ctx) _rab182c135RangeValue21() {
	__ractx.t11 = __ractx.v4
}
func (__ractx *_rab182c135Ctx) _rab182c135Cond24() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rab182c135Ctx) _rab182c135Then25() {
	{
		__ractx.t1 = __ractx.v8
		panic(_rab182c135Return)
	}
}
func (__ractx *_rab182c135Ctx) _rab182c135If23() {
	if __ractx._rab182c135Cond24() {
		__ractx._rab182c135Then25()
	}
}
func (__ractx *_rab182c135Ctx) _rab182c135Loop22() {
	__ractx._rab182c135If23()
}
func (__ractx *_rab182c135Ctx) _rab182c135Range20() {
	__ractx._rab182c135RangeValue21()
	for __ractx.v8 = range __ractx.t11 {
		if _rab182c135RunLoop(2, func() {
			__ractx._rab182c135Loop22()
		}) {
			return
		}
	}
}
func (__ractx *_rab182c135Ctx) execute() {
	__ractx._rab182c135Step1()
	__ractx._rab182c135If2()
	__ractx._rab182c135Step8()
	{
		__ractx.v5 = *new(sync.WaitGroup)
	}
	__ractx._rab182c135Range9()
	__ractx._rab182c135Step19()
	__ractx._rab182c135Range20()
	{
		__ractx.t1 = os.Remove(__ractx.v0)
		panic(_rab182c135Return)
	}
}

var _rab182c135Return = &struct{}{}

type _rab182c135Loop struct {
	id        int
	breakLoop bool
}

func _rab182c135RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab182c135RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab182c135Return {
		panic(value)
	}
}
func _rab182c135RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab182c135RecoverLoop(id, recover())
	}()
	fn()
	return
}
