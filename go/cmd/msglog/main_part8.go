package main

import (
	"fmt"
	"time"
)

func (__ractx *_ra245246c7Ctx) _ra245246c7Cond45() bool {
	return __ractx.v4.CacheWrite > 0
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step47() {
	__ractx.v10 = fmt.Sprintf(", cache write %d", __ractx.v4.CacheWrite)
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Then46() {
	__ractx._ra245246c7Step47()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7If44() {
	if __ractx._ra245246c7Cond45() {
		__ractx._ra245246c7Then46()
	}
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step48() {
	fmt.Printf("   ↳ TTFT %s | total %s | input %d (cached %d%s) output %d\n",
		dur(time.Duration(__ractx.v4.TTFTMs)*time.Millisecond),
		dur(time.Duration(__ractx.v4.Ms)*time.Millisecond),
		__ractx.v4.Input, __ractx.v4.Cached, __ractx.v10, __ractx.v4.Output)
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Then42() {
	__ractx._ra245246c7Step43()
	__ractx._ra245246c7If44()
	__ractx._ra245246c7Step48()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7If40() {
	if __ractx._ra245246c7Cond41() {
		__ractx._ra245246c7Then42()
	}
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Cond50() bool {
	return __ractx.v3 < len(__ractx.v1)-1
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step52() {
	fmt.Println()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Then51() {
	__ractx._ra245246c7Step52()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7If49() {
	if __ractx._ra245246c7Cond50() {
		__ractx._ra245246c7Then51()
	}
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Loop6() {
	__ractx._ra245246c7Step7()
	__ractx._ra245246c7If8()
	__ractx._ra245246c7Switch12()
	__ractx._ra245246c7If40()
	__ractx._ra245246c7If49()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Range4() {
	__ractx._ra245246c7RangeValue5()
	for __ractx.v3, __ractx.v4 = range __ractx.t12 {
		if _ra245246c7RunLoop(1, func() {
			__ractx._ra245246c7Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra245246c7Ctx) execute() {
	__ractx._ra245246c7Step1()
	__ractx._ra245246c7Step2()
	__ractx._ra245246c7Step3()
	__ractx._ra245246c7Range4()
}

var _ra245246c7Return = &struct{}{}

type _ra245246c7Loop struct {
	id        int
	breakLoop bool
}

func _ra245246c7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra245246c7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra245246c7Return {
		panic(value)
	}
}
