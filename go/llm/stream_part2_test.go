package llm

func (__ractx *_ra88efbd90Ctx) _ra88efbd90If7() {
	if __ractx._ra88efbd90Cond8() {
		__ractx._ra88efbd90Then9()
	}
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Cond12() bool {
	return __ractx.v4.TTFT <= 0
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Step14() {
	__ractx.v0.Fatal("TTFT was not measured")
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Then13() {
	__ractx._ra88efbd90Step14()
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90If11() {
	if __ractx._ra88efbd90Cond12() {
		__ractx._ra88efbd90Then13()
	}
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Cond16() bool {
	return _raAny(func() bool {
		return __ractx.v4.Usage.Input != 36
	}, func() bool {
		return __ractx.v4.Usage.CacheRead != 64
	}, func() bool {
		return __ractx.v4.Usage.Output != 2
	})
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Step18() {
	__ractx.v0.Fatalf("usage is not aligned: %+v", __ractx.v4.Usage)
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Then17() {
	__ractx._ra88efbd90Step18()
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90If15() {
	if __ractx._ra88efbd90Cond16() {
		__ractx._ra88efbd90Then17()
	}
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Cond20() bool {
	return __ractx.v4.Usage.Reasoning != 1
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Step22() {
	__ractx.v0.Fatalf("streaming reasoning tokens were not parsed: %+v", __ractx.v4.Usage)
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Then21() {
	__ractx._ra88efbd90Step22()
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90If19() {
	if __ractx._ra88efbd90Cond20() {
		__ractx._ra88efbd90Then21()
	}
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Step23() {
	__ractx.v6 = decodeBody(__ractx.v0, __ractx.v2.body)
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Cond25() bool {
	return __ractx.v6["stream"] != true
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Step27() {
	__ractx.v0.Fatal("streaming was not requested")
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Then26() {
	__ractx._ra88efbd90Step27()
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90If24() {
	if __ractx._ra88efbd90Cond25() {
		__ractx._ra88efbd90Then26()
	}
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Step28() {
	__ractx.v7, _ = __ractx.v6["stream_options"].(map[string]any)
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Cond30() bool {
	return __ractx.v7["include_usage"] != true
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Step32() {
	__ractx.v0.Fatal("include_usage was not requested")
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Then31() {
	__ractx._ra88efbd90Step32()
}
