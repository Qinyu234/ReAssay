package kernel

import "reassay/world"

func (__ractx *_ra4330907fCtx) _ra4330907fIfInit41() {
	_, __ractx.v9 = __ractx.v1.Apply(Meta{Actor: ActorHuman}, []world.Op{__ractx.v8.Inverse})
}
func (__ractx *_ra4330907fCtx) _ra4330907fStep43() {
	__ractx.v0.Fatalf("apply inverse: %v", __ractx.v9)
}
func (__ractx *_ra4330907fCtx) _ra4330907fThen42() {
	__ractx._ra4330907fStep43()
}
func (__ractx *_ra4330907fCtx) _ra4330907fIf39() {
	__ractx._ra4330907fIfInit41()
	if __ractx._ra4330907fCond40() {
		__ractx._ra4330907fThen42()
	}
}
func (__ractx *_ra4330907fCtx) _ra4330907fCond45() bool {
	return __ractx.v10 != "hello"
}
func (__ractx *_ra4330907fCtx) _ra4330907fIfInit46() {
	__ractx.v10 = mustRead(__ractx.v0, __ractx.v1, "a.txt")
}
func (__ractx *_ra4330907fCtx) _ra4330907fStep48() {
	__ractx.v0.Fatalf("content after restore = %q", __ractx.v10)
}
func (__ractx *_ra4330907fCtx) _ra4330907fThen47() {
	__ractx._ra4330907fStep48()
}
func (__ractx *_ra4330907fCtx) _ra4330907fIf44() {
	__ractx._ra4330907fIfInit46()
	if __ractx._ra4330907fCond45() {
		__ractx._ra4330907fThen47()
	}
}
func (__ractx *_ra4330907fCtx) execute() {
	__ractx._ra4330907fStep1()
	__ractx._ra4330907fIf2()
	__ractx._ra4330907fStep7()
	__ractx._ra4330907fIf8()
	__ractx._ra4330907fIf12()
	__ractx._ra4330907fIf16()
	__ractx._ra4330907fIf21()
	__ractx._ra4330907fStep25()
	__ractx._ra4330907fIf26()
	__ractx._ra4330907fStep30()
	__ractx._ra4330907fIf31()
	__ractx._ra4330907fIf35()
	__ractx._ra4330907fIf39()
	__ractx._ra4330907fIf44()
}

var _ra4330907fReturn = &struct{}{}

type _ra4330907fLoop struct {
	id        int
	breakLoop bool
}

func _ra4330907fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4330907fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4330907fReturn {
		panic(value)
	}
}
func _ra4330907fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4330907fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4330907fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4330907fLoop)
	if !_ra4330907fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4330907fLoopMatches(signal _ra4330907fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
