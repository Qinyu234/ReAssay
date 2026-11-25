package llm

import "strings"

func (__ractx *_ra91e8087fCtx) _ra91e8087fCond9() bool {
	return __ractx.v3.Text != "here!"
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fStep11() {
	__ractx.v0.Fatalf("text = %q", __ractx.v3.Text)
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fThen10() {
	__ractx._ra91e8087fStep11()
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fIf8() {
	if __ractx._ra91e8087fCond9() {
		__ractx._ra91e8087fThen10()
	}
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fCond13() bool {
	return !strings.Contains(__ractx.v2.path, ":streamGenerateContent")
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fStep15() {
	__ractx.v0.Fatalf("path = %q", __ractx.v2.path)
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fThen14() {
	__ractx._ra91e8087fStep15()
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fIf12() {
	if __ractx._ra91e8087fCond13() {
		__ractx._ra91e8087fThen14()
	}
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fCond17() bool {
	return __ractx.v2.query != "alt=sse"
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fStep19() {
	__ractx.v0.Fatalf("query = %q", __ractx.v2.query)
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fThen18() {
	__ractx._ra91e8087fStep19()
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fIf16() {
	if __ractx._ra91e8087fCond17() {
		__ractx._ra91e8087fThen18()
	}
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fCond21() bool {
	return __ractx.v3.Usage.Output != 45
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fStep23() {
	__ractx.v0.Fatalf("output should include reasoning: %+v", __ractx.v3.Usage)
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fThen22() {
	__ractx._ra91e8087fStep23()
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fIf20() {
	if __ractx._ra91e8087fCond21() {
		__ractx._ra91e8087fThen22()
	}
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fCond25() bool {
	return __ractx.v3.Usage.Reasoning != 40
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fStep27() {
	__ractx.v0.Fatalf("reasoning tokens are not reported separately: %+v", __ractx.v3.Usage)
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fThen26() {
	__ractx._ra91e8087fStep27()
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fIf24() {
	if __ractx._ra91e8087fCond25() {
		__ractx._ra91e8087fThen26()
	}
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fCond29() bool {
	return __ractx.v3.Usage.Input != 36 || __ractx.v3.Usage.CacheRead != 64
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fStep31() {
	__ractx.v0.Fatalf("input is not aligned: %+v", __ractx.v3.Usage)
}
