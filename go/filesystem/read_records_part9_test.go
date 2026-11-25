package filesystem

import "reassay/world"

func (__ractx *_ra74eef5acCtx) _ra74eef5acThen15() {
	__ractx._ra74eef5acStep16()
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acIf13() {
	if __ractx._ra74eef5acCond14() {
		__ractx._ra74eef5acThen15()
	}
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acCond18() bool {
	return __ractx.v2.Reads[0].Digest == __ractx.v4.Reads[0].Digest
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acStep20() {
	__ractx.v0.Fatalf("digest did not change after the write: %s", __ractx.v2.Reads[0].Digest)
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acThen19() {
	__ractx._ra74eef5acStep20()
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acIf17() {
	if __ractx._ra74eef5acCond18() {
		__ractx._ra74eef5acThen19()
	}
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acCond22() bool {
	return __ractx.v4.Reads[0].Digest != world.DigestOf([]byte("new\n"))
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acStep24() {
	__ractx.v0.Fatalf("digest is not the new content: %s", __ractx.v4.Reads[0].Digest)
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acThen23() {
	__ractx._ra74eef5acStep24()
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acIf21() {
	if __ractx._ra74eef5acCond22() {
		__ractx._ra74eef5acThen23()
	}
}
func (__ractx *_ra74eef5acCtx) execute() {
	__ractx._ra74eef5acStep1()
	__ractx._ra74eef5acStep2()
	__ractx._ra74eef5acIf3()
	__ractx._ra74eef5acIf7()
	__ractx._ra74eef5acStep12()
	__ractx._ra74eef5acIf13()
	__ractx._ra74eef5acIf17()
	__ractx._ra74eef5acIf21()
}

var _ra74eef5acReturn = &struct{}{}

type _ra74eef5acLoop struct {
	id        int
	breakLoop bool
}

func _ra74eef5acRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra74eef5acRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra74eef5acReturn {
		panic(value)
	}
}
func _ra74eef5acRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra74eef5acRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra74eef5acRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra74eef5acLoop)
	if !_ra74eef5acLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra74eef5acLoopMatches(signal _ra74eef5acLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
