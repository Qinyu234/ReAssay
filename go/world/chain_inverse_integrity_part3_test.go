package world

import "strings"

func (__ractx *_raa415542dCtx) _raa415542dCond38() bool {
	return len(__ractx.v11[1].Pairs) == 0 || len(__ractx.v11[1].Pairs[0].Inverse.Content) == 0
}
func (__ractx *_raa415542dCtx) _raa415542dStep40() {
	__ractx.v0.Fatal("test setup needs an inverse with content")
}
func (__ractx *_raa415542dCtx) _raa415542dThen39() {
	__ractx._raa415542dStep40()
}
func (__ractx *_raa415542dCtx) _raa415542dIf37() {
	if __ractx._raa415542dCond38() {
		__ractx._raa415542dThen39()
	}
}
func (__ractx *_raa415542dCtx) _raa415542dStep41() {
	__ractx.v11[1].Pairs[0].Inverse.Content = []byte("attacker-bytes\n")
	rewriteChain(__ractx.v0, __ractx.v2, __ractx.v11)
}
func (__ractx *_raa415542dCtx) _raa415542dCond43() bool {
	return __ractx.v12 == nil
}
func (__ractx *_raa415542dCtx) _raa415542dIfInit44() {
	__ractx.v12 = __ractx.v2.Verify()
}
func (__ractx *_raa415542dCtx) _raa415542dStep46() {
	__ractx.v0.Fatal("verify accepted a rewritten inverse")
}
func (__ractx *_raa415542dCtx) _raa415542dThen45() {
	__ractx._raa415542dStep46()
}
func (__ractx *_raa415542dCtx) _raa415542dIf42() {
	__ractx._raa415542dIfInit44()
	if __ractx._raa415542dCond43() {
		__ractx._raa415542dThen45()
		return
	} else {
		__ractx._raa415542dElse47()
	}
}
func (__ractx *_raa415542dCtx) _raa415542dCond49() bool {
	return !strings.Contains(__ractx.v12.Error(), "hash")
}
func (__ractx *_raa415542dCtx) _raa415542dStep51() {
	__ractx.v0.Fatalf("unexpected error: %v", __ractx.v12)
}
func (__ractx *_raa415542dCtx) _raa415542dThen50() {
	__ractx._raa415542dStep51()
}
func (__ractx *_raa415542dCtx) _raa415542dIf48() {
	if __ractx._raa415542dCond49() {
		__ractx._raa415542dThen50()
	}
}
func (__ractx *_raa415542dCtx) _raa415542dElse47() {
	__ractx._raa415542dIf48()
}
func (__ractx *_raa415542dCtx) execute() {
	__ractx._raa415542dStep1()
	__ractx._raa415542dIf2()
	__ractx._raa415542dRange6()
	__ractx._raa415542dRange14()
	__ractx._raa415542dIf27()
	__ractx._raa415542dStep32()
	__ractx._raa415542dIf33()
	__ractx._raa415542dIf37()
	__ractx._raa415542dStep41()
	__ractx._raa415542dIf42()
}

var _raa415542dReturn = &struct{}{}

type _raa415542dLoop struct {
	id        int
	breakLoop bool
}

func _raa415542dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa415542dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa415542dReturn {
		panic(value)
	}
}
