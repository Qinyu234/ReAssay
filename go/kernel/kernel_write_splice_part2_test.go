package kernel

import "reassay/world"

func (__ractx *_ra8480cfadCtx) _ra8480cfadStep18() {
	__ractx.v8 = __ractx.v6[len(__ractx.v6)-1]
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadCond20() bool {
	return __ractx.v9 != world.KindSplice
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadIfInit21() {
	__ractx.v9 = __ractx.v8.Pairs[0].Forward.Kind
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadStep23() {
	__ractx.v0.Fatalf("save used %s, want %s", __ractx.v9, world.KindSplice)
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadThen22() {
	__ractx._ra8480cfadStep23()
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadIf19() {
	__ractx._ra8480cfadIfInit21()
	if __ractx._ra8480cfadCond20() {
		__ractx._ra8480cfadThen22()
	}
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadCond25() bool {
	return __ractx.v10 != string(__ractx.v4)
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadIfInit26() {
	__ractx.v10 = mustRead(__ractx.v0, __ractx.v1, "a.txt")
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadStep28() {
	__ractx.v0.Fatalf("content = %q", __ractx.v10)
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadThen27() {
	__ractx._ra8480cfadStep28()
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadIf24() {
	__ractx._ra8480cfadIfInit26()
	if __ractx._ra8480cfadCond25() {
		__ractx._ra8480cfadThen27()
	}
}
func (__ractx *_ra8480cfadCtx) execute() {
	__ractx._ra8480cfadStep1()
	__ractx._ra8480cfadIf2()
	__ractx._ra8480cfadStep7()
	__ractx._ra8480cfadIf8()
	__ractx._ra8480cfadStep13()
	__ractx._ra8480cfadIf14()
	__ractx._ra8480cfadStep18()
	__ractx._ra8480cfadIf19()
	__ractx._ra8480cfadIf24()
}

var _ra8480cfadReturn = &struct{}{}

type _ra8480cfadLoop struct {
	id        int
	breakLoop bool
}

func _ra8480cfadRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8480cfadRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8480cfadReturn {
		panic(value)
	}
}
func _ra8480cfadRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8480cfadRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8480cfadRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8480cfadLoop)
	if !_ra8480cfadLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
