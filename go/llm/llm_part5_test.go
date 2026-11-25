package llm

func (__ractx *_rafca5724cCtx) _rafca5724cIf12() {
	if __ractx._rafca5724cCond13() {
		__ractx._rafca5724cThen14()
	}
}
func (__ractx *_rafca5724cCtx) _rafca5724cCond17() bool {
	return __ractx.v2.header.Get("anthropic-version") == ""
}
func (__ractx *_rafca5724cCtx) _rafca5724cStep19() {
	__ractx.v0.Fatal("missing anthropic-version")
}
func (__ractx *_rafca5724cCtx) _rafca5724cThen18() {
	__ractx._rafca5724cStep19()
}
func (__ractx *_rafca5724cCtx) _rafca5724cIf16() {
	if __ractx._rafca5724cCond17() {
		__ractx._rafca5724cThen18()
	}
}
func (__ractx *_rafca5724cCtx) _rafca5724cStep20() {
	__ractx.v5 = decodeBody(__ractx.v0, __ractx.v2.body)
}
func (__ractx *_rafca5724cCtx) _rafca5724cCond22() bool {
	return __ractx.v5["system"] != "you are an assistant"
}
func (__ractx *_rafca5724cCtx) _rafca5724cStep24() {
	__ractx.v0.Fatalf("system should be a separate field: %v", __ractx.v5["system"])
}
func (__ractx *_rafca5724cCtx) _rafca5724cThen23() {
	__ractx._rafca5724cStep24()
}
func (__ractx *_rafca5724cCtx) _rafca5724cIf21() {
	if __ractx._rafca5724cCond22() {
		__ractx._rafca5724cThen23()
	}
}
func (__ractx *_rafca5724cCtx) _rafca5724cCond26() bool {
	return __ractx.v5["max_tokens"].(float64) != 1024
}
func (__ractx *_rafca5724cCtx) _rafca5724cStep28() {
	__ractx.v0.Fatalf("max_tokens = %v", __ractx.v5["max_tokens"])
}
func (__ractx *_rafca5724cCtx) _rafca5724cThen27() {
	__ractx._rafca5724cStep28()
}
func (__ractx *_rafca5724cCtx) _rafca5724cIf25() {
	if __ractx._rafca5724cCond26() {
		__ractx._rafca5724cThen27()
	}
}
func (__ractx *_rafca5724cCtx) _rafca5724cCond30() bool {
	return __ractx.v3.Text != "OK"
}
func (__ractx *_rafca5724cCtx) _rafca5724cStep32() {
	__ractx.v0.Fatalf("multiple text blocks should be concatenated, got %q", __ractx.v3.Text)
}
func (__ractx *_rafca5724cCtx) _rafca5724cThen31() {
	__ractx._rafca5724cStep32()
}
func (__ractx *_rafca5724cCtx) _rafca5724cIf29() {
	if __ractx._rafca5724cCond30() {
		__ractx._rafca5724cThen31()
	}
}
func (__ractx *_rafca5724cCtx) _rafca5724cCond34() bool {
	return __ractx.v3.Usage.Input != 12 || __ractx.v3.Usage.CacheRead != 900
}
func (__ractx *_rafca5724cCtx) _rafca5724cStep36() {
	__ractx.v0.Fatalf("usage is not aligned: %+v", __ractx.v3.Usage)
}
func (__ractx *_rafca5724cCtx) _rafca5724cThen35() {
	__ractx._rafca5724cStep36()
}
func (__ractx *_rafca5724cCtx) _rafca5724cIf33() {
	if __ractx._rafca5724cCond34() {
		__ractx._rafca5724cThen35()
	}
}
