package store

import "time"

func (__ractx *_ra634e7aaeCtx) _ra634e7aaeRangeValue33() {
	__ractx.t13 = __ractx.v7
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep35() {
	__ractx.v10 = Summarize(__ractx.v9)
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep36() {
	__ractx.v11 = __ractx.v8[__ractx.v9.ID()]
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeCond38() bool {
	return _raAny(func() bool {
		return __ractx.v10.Turns != __ractx.v11.Turns
	}, func() bool {
		return __ractx.v10.Input !=
			__ractx.v11.Input
	}, func() bool {
		return __ractx.v10.Cached != __ractx.v11.Cached
	}, func() bool {
		return __ractx.v10.Output != __ractx.v11.Output
	})
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep40() {
	__ractx.v0.Fatalf("%s summary is wrong: %+v, want %+v", __ractx.v9.ID(), __ractx.v10, __ractx.v11)
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeThen39() {
	__ractx._ra634e7aaeStep40()
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeIf37() {
	if __ractx._ra634e7aaeCond38() {
		__ractx._ra634e7aaeThen39()
	}
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeCond42() bool {
	return __ractx.v10.AvgTTFT() != time.Duration(__ractx.v11.TTFTMs/
		__ractx.v11.Turns)*time.Millisecond || __ractx.v10.AvgMs() !=
		time.Duration(__ractx.v11.Ms/__ractx.v11.Turns)*time.Millisecond
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep44() {
	__ractx.v0.Fatalf("%s average timing is wrong: %v %v", __ractx.v9.ID(), __ractx.v10.AvgTTFT(), __ractx.v10.AvgMs())
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeThen43() {
	__ractx._ra634e7aaeStep44()
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeIf41() {
	if __ractx._ra634e7aaeCond42() {
		__ractx._ra634e7aaeThen43()
	}
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeLoop34() {
	__ractx._ra634e7aaeStep35()
	__ractx._ra634e7aaeStep36()
	__ractx._ra634e7aaeIf37()
	__ractx._ra634e7aaeIf41()
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeRange32() {
	__ractx._ra634e7aaeRangeValue33()
	for _, __ractx.v9 = range __ractx.t13 {
		if _ra634e7aaeRunLoop(1, func() {
			__ractx._ra634e7aaeLoop34()
		}) {
			return
		}
	}
}
func (__ractx *_ra634e7aaeCtx) execute() {
	__ractx._ra634e7aaeStep1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra634e7aaeStep2()
	__ractx._ra634e7aaeIf3()
	__ractx._ra634e7aaeIf7()
	__ractx._ra634e7aaeStep12()
	__ractx._ra634e7aaeIf13()
	__ractx._ra634e7aaeIf17()
	__ractx._ra634e7aaeStep22()
	__ractx._ra634e7aaeIf23()
	__ractx._ra634e7aaeIf27()
	__ractx._ra634e7aaeStep31()
	__ractx._ra634e7aaeRange32()
}

var _ra634e7aaeReturn = &struct{}{}

type _ra634e7aaeLoop struct {
	id        int
	breakLoop bool
}

func _ra634e7aaeRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
