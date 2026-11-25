package world

import "bytes"

func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIf37() {
	if __ractx._raf09c6dcaCond38() {
		__ractx._raf09c6dcaThen39()
	}
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaCond42() bool {
	return __ractx.v11 != nil
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIfInit43() {
	__ractx.v11 = __ractx.v9[0].Inverse.Apply(__ractx.v1)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep45() {
	__ractx.v0.Fatal(__ractx.v11)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaThen44() {
	__ractx._raf09c6dcaStep45()
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIf41() {
	__ractx._raf09c6dcaIfInit43()
	if __ractx._raf09c6dcaCond42() {
		__ractx._raf09c6dcaThen44()
	}
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep46() {
	__ractx.v12, __ractx.v5 = __ractx.v1.ReadBytes("big.txt")
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaCond48() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep50() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaThen49() {
	__ractx._raf09c6dcaStep50()
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIf47() {
	if __ractx._raf09c6dcaCond48() {
		__ractx._raf09c6dcaThen49()
	}
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaCond52() bool {
	return !bytes.Equal(__ractx.v12, __ractx.v2)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep54() {
	__ractx.v0.Fatal("undo did not restore the exact bytes")
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaThen53() {
	__ractx._raf09c6dcaStep54()
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIf51() {
	if __ractx._raf09c6dcaCond52() {
		__ractx._raf09c6dcaThen53()
	}
}
func (__ractx *_raf09c6dcaCtx) execute() {
	__ractx._raf09c6dcaStep1()
	__ractx._raf09c6dcaIf2()
	__ractx._raf09c6dcaStep7()
	__ractx._raf09c6dcaIf8()
	__ractx._raf09c6dcaStep12()
	__ractx._raf09c6dcaIf13()
	__ractx._raf09c6dcaStep18()
	__ractx._raf09c6dcaIf19()
	__ractx._raf09c6dcaStep23()
	__ractx._raf09c6dcaIf24()
	__ractx._raf09c6dcaIf28()
	__ractx._raf09c6dcaStep32()
	__ractx._raf09c6dcaIf33()
	__ractx._raf09c6dcaIf37()
	__ractx._raf09c6dcaIf41()
	__ractx._raf09c6dcaStep46()
	__ractx._raf09c6dcaIf47()
	__ractx._raf09c6dcaIf51()
}

var _raf09c6dcaReturn = &struct{}{}

type _raf09c6dcaLoop struct {
	id        int
	breakLoop bool
}

func _raf09c6dcaRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
