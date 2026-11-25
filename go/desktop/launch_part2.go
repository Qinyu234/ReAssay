package desktop

import (
	"fmt"
	"path/filepath"
)

func (__ractx *_raf11df14eCtx) _raf11df14eIfInit18() {
	__ractx.v7 = __ractx.v4(__ractx.v5, BrowserArgs(__ractx.v1))
}
func (__ractx *_raf11df14eCtx) _raf11df14eStep20() {
	fmt.Fprintf(__ractx.v2, "Could not launch %s: %v. Open the URL above in a browser.\n",
		filepath.Base(__ractx.v5), __ractx.v7)
}
func (__ractx *_raf11df14eCtx) _raf11df14eThen19() {
	__ractx._raf11df14eStep20()
}
func (__ractx *_raf11df14eCtx) _raf11df14eIf16() {
	__ractx._raf11df14eIfInit18()
	if __ractx._raf11df14eCond17() {
		__ractx._raf11df14eThen19()
	}
}
func (__ractx *_raf11df14eCtx) execute() {
	__ractx._raf11df14eStep1()
	__ractx._raf11df14eIf2()
	__ractx._raf11df14eStep6()
	__ractx._raf11df14eIf7()
	__ractx._raf11df14eStep11()
	__ractx._raf11df14eIf12()
	__ractx._raf11df14eIf16()
}

var _raf11df14eReturn = &struct{}{}

type _raf11df14eLoop struct {
	id        int
	breakLoop bool
}

func _raf11df14eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf11df14eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf11df14eReturn {
		panic(value)
	}
}
func _raf11df14eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf11df14eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf11df14eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf11df14eLoop)
	if !_raf11df14eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf11df14eLoopMatches(signal _raf11df14eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf11df14eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf11df14eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
