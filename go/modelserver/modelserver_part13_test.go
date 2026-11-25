package modelserver_test

import "strings"

func (__ractx *_raee77745cCtx) _raee77745cStep11() {
	__ractx.v0.Fatalf("Content-Type = %q", __ractx.v6)
}
func (__ractx *_raee77745cCtx) _raee77745cThen10() {
	__ractx._raee77745cStep11()
}
func (__ractx *_raee77745cCtx) _raee77745cIf7() {
	__ractx._raee77745cIfInit9()
	if __ractx._raee77745cCond8() {
		__ractx._raee77745cThen10()
	}
}
func (__ractx *_raee77745cCtx) _raee77745cStep12() {
	__ractx.v7, __ractx.v8 = parseSSE(__ractx.v0, string(__ractx.v5))
}
func (__ractx *_raee77745cCtx) _raee77745cCond14() bool {
	return len(__ractx.v7) < 2
}
func (__ractx *_raee77745cCtx) _raee77745cStep16() {
	__ractx.v0.Fatalf("received only %d chunks: %s", len(__ractx.v7), __ractx.v5)
}
func (__ractx *_raee77745cCtx) _raee77745cThen15() {
	__ractx._raee77745cStep16()
}
func (__ractx *_raee77745cCtx) _raee77745cIf13() {
	if __ractx._raee77745cCond14() {
		__ractx._raee77745cThen15()
	}
}
func (__ractx *_raee77745cCtx) _raee77745cCond18() bool {
	return strings.Join(__ractx.v7, "") != "done for this round."
}
func (__ractx *_raee77745cCtx) _raee77745cStep20() {
	__ractx.v0.Fatalf("concatenated chunks = %q", strings.Join(__ractx.v7, ""))
}
func (__ractx *_raee77745cCtx) _raee77745cThen19() {
	__ractx._raee77745cStep20()
}
func (__ractx *_raee77745cCtx) _raee77745cIf17() {
	if __ractx._raee77745cCond18() {
		__ractx._raee77745cThen19()
	}
}
func (__ractx *_raee77745cCtx) _raee77745cCond22() bool {
	return __ractx.v8 == nil || __ractx.v8.Response.Text != "done for this round."
}
func (__ractx *_raee77745cCtx) _raee77745cStep24() {
	__ractx.v0.Fatalf("final frame = %+v", __ractx.v8)
}
func (__ractx *_raee77745cCtx) _raee77745cThen23() {
	__ractx._raee77745cStep24()
}
func (__ractx *_raee77745cCtx) _raee77745cIf21() {
	if __ractx._raee77745cCond22() {
		__ractx._raee77745cThen23()
	}
}
func (__ractx *_raee77745cCtx) _raee77745cCond26() bool {
	return __ractx.v8.Response.Usage.Output != 5 || __ractx.v8.Response.Usage.Reasoning != 2
}
func (__ractx *_raee77745cCtx) _raee77745cStep28() {
	__ractx.v0.Fatalf("streaming final frame usage = %+v", __ractx.v8.Response.Usage)
}
func (__ractx *_raee77745cCtx) _raee77745cThen27() {
	__ractx._raee77745cStep28()
}
func (__ractx *_raee77745cCtx) _raee77745cIf25() {
	if __ractx._raee77745cCond26() {
		__ractx._raee77745cThen27()
	}
}
func (__ractx *_raee77745cCtx) execute() {
	__ractx._raee77745cStep1()
	__ractx._raee77745cStep2()
	__ractx._raee77745cIf3()
	__ractx._raee77745cIf7()
	__ractx._raee77745cStep12()
	__ractx._raee77745cIf13()
	__ractx._raee77745cIf17()
	__ractx._raee77745cIf21()
	__ractx._raee77745cIf25()
}
