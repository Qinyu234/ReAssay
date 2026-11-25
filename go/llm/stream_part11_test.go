package llm

import (
	"strings"
	"testing"
)

func TestReadSSEHandlesRealWorldFraming(t *testing.T) {
	__ractx := &_ra3c8f52ccCtx{v0: t}
	defer func() {
		value := recover()
		_ra3c8f52ccRecoverReturn(value)
	}()
	defer func() {
		_ra3c8f52ccRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra3c8f52ccCtx struct {
	v0     *testing.T
	v1     string
	v2     []sseEvent
	v3     error
	defers []func()
}

func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccStep1() {
	__ractx.v1 = ": keep-alive\r\n" + "event: ping\r\n" +
		"data: {\"a\":1}\r\n" + "\r\n" + "data:line1\n" + "data:line2\n" + "\n"
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccStep2() {
	__ractx.v3 = readSSE(strings.NewReader(__ractx.v1), func(ev sseEvent) error {
		__ractx.v2 = append(__ractx.v2, ev)
		return nil
	})
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccStep6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccThen5() {
	__ractx._ra3c8f52ccStep6()
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccIf3() {
	if __ractx._ra3c8f52ccCond4() {
		__ractx._ra3c8f52ccThen5()
	}
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccCond8() bool {
	return len(__ractx.v2) != 2
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccStep10() {
	__ractx.v0.Fatalf("expected 2 frames, got %d: %+v", len(__ractx.v2), __ractx.v2)
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccThen9() {
	__ractx._ra3c8f52ccStep10()
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccIf7() {
	if __ractx._ra3c8f52ccCond8() {
		__ractx._ra3c8f52ccThen9()
	}
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccCond12() bool {
	return __ractx.v2[0].Event != "ping" || __ractx.v2[0].Data != `{"a":1}`
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccStep14() {
	__ractx.v0.Fatalf("first frame is wrong: %+v", __ractx.v2[0])
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccThen13() {
	__ractx._ra3c8f52ccStep14()
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccIf11() {
	if __ractx._ra3c8f52ccCond12() {
		__ractx._ra3c8f52ccThen13()
	}
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccCond16() bool {
	return __ractx.v2[1].Data != "line1\nline2"
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccStep18() {
	__ractx.v0.Fatalf("multiline data concatenation is wrong: %q", __ractx.v2[1].Data)
}
func (__ractx *_ra3c8f52ccCtx) _ra3c8f52ccThen17() {
	__ractx._ra3c8f52ccStep18()
}
