package world

import "path/filepath"

func (__ractx *_ra35d646acCtx) _ra35d646acThen18() {
	__ractx._ra35d646acStep19()
}
func (__ractx *_ra35d646acCtx) _ra35d646acIf16() {
	if __ractx._ra35d646acCond17() {
		__ractx._ra35d646acThen18()
	}
}
func (__ractx *_ra35d646acCtx) _ra35d646acStep20() {
	__ractx.v6, __ractx.v4 = filepath.Glob(filepath.Join(__ractx.v1.Root(), ".reassay-write-*"))
}
func (__ractx *_ra35d646acCtx) _ra35d646acCond22() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra35d646acCtx) _ra35d646acStep24() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra35d646acCtx) _ra35d646acThen23() {
	__ractx._ra35d646acStep24()
}
func (__ractx *_ra35d646acCtx) _ra35d646acIf21() {
	if __ractx._ra35d646acCond22() {
		__ractx._ra35d646acThen23()
	}
}
func (__ractx *_ra35d646acCtx) _ra35d646acCond26() bool {
	return len(__ractx.v6) != 0
}
func (__ractx *_ra35d646acCtx) _ra35d646acStep28() {
	__ractx.v0.Fatalf("temp files left behind after the write: %v", __ractx.v6)
}
func (__ractx *_ra35d646acCtx) _ra35d646acThen27() {
	__ractx._ra35d646acStep28()
}
func (__ractx *_ra35d646acCtx) _ra35d646acIf25() {
	if __ractx._ra35d646acCond26() {
		__ractx._ra35d646acThen27()
	}
}
func (__ractx *_ra35d646acCtx) execute() {
	__ractx._ra35d646acStep1()
	{
		__ractx.v3 = *new([]byte)
	}
	{
		__ractx.v4 = *new(error)
	}
	__ractx._ra35d646acFor2()
	__ractx._ra35d646acIf12()
	__ractx._ra35d646acIf16()
	__ractx._ra35d646acStep20()
	__ractx._ra35d646acIf21()
	__ractx._ra35d646acIf25()
}

var _ra35d646acReturn = &struct{}{}

type _ra35d646acLoop struct {
	id        int
	breakLoop bool
}

func _ra35d646acRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra35d646acRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra35d646acReturn {
		panic(value)
	}
}
func _ra35d646acRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra35d646acRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra35d646acRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra35d646acLoop)
	if !_ra35d646acLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
