package modelserver

import "reassay/store"

func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Cond19() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68IfInit20() {
	__ractx.v8 = appendEventOnce(__ractx.v0.sessions, __ractx.v6,
		store.Event{ID: __ractx.v3.ID + ":prompt", Type: "message", Dir: "out", Role: "user", Content: __ractx.v3.Prompt})
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Then21() {
	{
		__ractx.t4, __ractx.t5 = nil, storeError(__ractx.v8)
		panic(_ra2bc7cd68Return)
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68If18() {
	__ractx._ra2bc7cd68IfInit20()
	if __ractx._ra2bc7cd68Cond19() {
		__ractx._ra2bc7cd68Then21()
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Step22() {
	__ractx.v6, __ractx.v7 = __ractx.v0.sessions.Load(__ractx.v2)
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Cond24() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Then25() {
	{
		__ractx.t4, __ractx.t5 = nil, storeError(__ractx.v7)
		panic(_ra2bc7cd68Return)
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68If23() {
	if __ractx._ra2bc7cd68Cond24() {
		__ractx._ra2bc7cd68Then25()
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Then17() {
	__ractx._ra2bc7cd68If18()
	__ractx._ra2bc7cd68Step22()
	__ractx._ra2bc7cd68If23()
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68If15() {
	if __ractx._ra2bc7cd68Cond16() {
		__ractx._ra2bc7cd68Then17()
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Step26() {
	__ractx.v9, __ractx.v10, __ractx.v7 = __ractx.v0.prepareSessionChat(__ractx.v2, __ractx.v6, __ractx.v3)
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Cond28() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68Then29() {
	{
		__ractx.t4, __ractx.t5 = nil, __ractx.v7
		panic(_ra2bc7cd68Return)
	}
}
func (__ractx *_ra2bc7cd68Ctx) _ra2bc7cd68If27() {
	if __ractx._ra2bc7cd68Cond28() {
		__ractx._ra2bc7cd68Then29()
	}
}
func (__ractx *_ra2bc7cd68Ctx) execute() {
	__ractx._ra2bc7cd68Step1()
	__ractx._ra2bc7cd68If2()
	__ractx._ra2bc7cd68If5()
	__ractx._ra2bc7cd68If8()
	__ractx._ra2bc7cd68If11()
	__ractx._ra2bc7cd68If15()
	__ractx._ra2bc7cd68Step26()
	__ractx._ra2bc7cd68If27()
	{
		__ractx.t4, __ractx.t5 = __ractx.v0.deliverSessionChat(__ractx.v1, __ractx.v2, __ractx.v9, __ractx.v10)
		panic(_ra2bc7cd68Return)
	}
}

var _ra2bc7cd68Return = &struct{}{}

type _ra2bc7cd68Loop struct {
	id        int
	breakLoop bool
}

func _ra2bc7cd68RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
