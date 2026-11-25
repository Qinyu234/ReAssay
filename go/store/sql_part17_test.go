package store

import "sync"

func (__ractx *_ra711bba47Ctx) _ra711bba47If47() {
	if __ractx._ra711bba47Cond48() {
		__ractx._ra711bba47Then49()
	}
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step51() {
	__ractx.v13[__ractx.v14.Seq] = true
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Loop46() {
	__ractx._ra711bba47If47()
	__ractx._ra711bba47Step51()
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Range44() {
	__ractx._ra711bba47RangeValue45()
	for _, __ractx.v14 = range __ractx.t18 {
		if _ra711bba47RunLoop(3, func() {
			__ractx._ra711bba47Loop46()
		}) {
			return
		}
	}
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Cond53() bool {
	return !__ractx.v13[0] || !__ractx.v13[1]
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step55() {
	__ractx.v0.Fatalf("seq should be 0 and 1, got %v", __ractx.v13)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Then54() {
	__ractx._ra711bba47Step55()
}
func (__ractx *_ra711bba47Ctx) _ra711bba47If52() {
	if __ractx._ra711bba47Cond53() {
		__ractx._ra711bba47Then54()
	}
}
func (__ractx *_ra711bba47Ctx) execute() {
	__ractx._ra711bba47Step1()
	__ractx._ra711bba47Step2()
	{
		deferFn := __ractx.v2.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra711bba47Step3()
	__ractx._ra711bba47If4()
	__ractx._ra711bba47Step8()
	{
		deferFn := __ractx.v5.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra711bba47Step9()
	__ractx._ra711bba47If10()
	__ractx._ra711bba47Step14()
	__ractx._ra711bba47If15()
	{
		__ractx.v8 = *new(sync.WaitGroup)
	}
	__ractx._ra711bba47Step19()
	__ractx._ra711bba47Range20()
	__ractx._ra711bba47Step25()
	__ractx._ra711bba47Step26()
	__ractx._ra711bba47Range27()
	__ractx._ra711bba47Step34()
	__ractx._ra711bba47If35()
	__ractx._ra711bba47If39()
	__ractx._ra711bba47Step43()
	__ractx._ra711bba47Range44()
	__ractx._ra711bba47If52()
}

var _ra711bba47Return = &struct{}{}

type _ra711bba47Loop struct {
	id        int
	breakLoop bool
}

func _ra711bba47RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra711bba47RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra711bba47Return {
		panic(value)
	}
}
