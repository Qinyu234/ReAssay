package bash

func (__ractx *_raccb94b9aCtx) _raccb94b9aIf31() {
	__ractx._raccb94b9aIfInit33()
	if __ractx._raccb94b9aCond32() {
		__ractx._raccb94b9aThen34()
	}
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aCond37() bool {
	return __ractx.v11 != __ractx.v9
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aIfInit38() {
	__ractx.v11 = HideHostRootText(nil, __ractx.v3, __ractx.v9)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep40() {
	__ractx.v0.Fatalf("text must not change when w is nil: %q", __ractx.v11)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aThen39() {
	__ractx._raccb94b9aStep40()
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aIf36() {
	__ractx._raccb94b9aIfInit38()
	if __ractx._raccb94b9aCond37() {
		__ractx._raccb94b9aThen39()
	}
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aCond42() bool {
	return __ractx.v12 != __ractx.v9
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aIfInit43() {
	__ractx.v12 = HideHostRootText(__ractx.v1, Mount{}, __ractx.v9)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep45() {
	__ractx.v0.Fatalf("text must not change when the mount is invalid: %q", __ractx.v12)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aThen44() {
	__ractx._raccb94b9aStep45()
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aIf41() {
	__ractx._raccb94b9aIfInit43()
	if __ractx._raccb94b9aCond42() {
		__ractx._raccb94b9aThen44()
	}
}
func (__ractx *_raccb94b9aCtx) execute() {
	__ractx._raccb94b9aStep1()
	__ractx._raccb94b9aIf2()
	__ractx._raccb94b9aStep6()
	__ractx._raccb94b9aRange7()
	__ractx._raccb94b9aStep20()
	__ractx._raccb94b9aStep21()
	__ractx._raccb94b9aIf22()
	__ractx._raccb94b9aIf26()
	__ractx._raccb94b9aStep30()
	__ractx._raccb94b9aIf31()
	__ractx._raccb94b9aIf36()
	__ractx._raccb94b9aIf41()
}

var _raccb94b9aReturn = &struct{}{}

type _raccb94b9aLoop struct {
	id        int
	breakLoop bool
}

func _raccb94b9aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raccb94b9aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raccb94b9aReturn {
		panic(value)
	}
}
func _raccb94b9aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raccb94b9aRecoverLoop(id, recover())
	}()
	fn()
	return
}
