package modelserver_test

func (__ractx *_ra6af25edcCtx) _ra6af25edcCond18() bool {
	return __ractx.v13.Configuration == nil
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep20() {
	__ractx.v0.Fatalf("the response did not include configuration: %s", __ractx.v12)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen19() {
	__ractx._ra6af25edcStep20()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf17() {
	if __ractx._ra6af25edcCond18() {
		__ractx._ra6af25edcThen19()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond22() bool {
	return _raAny(func() bool {
		return __ractx.v13.Configuration.ID != __ractx.v4
	}, func() bool {
		return __ractx.v13.Configuration.Revision != __ractx.v5.Revision
	}, func() bool {
		return __ractx.v13.Configuration.Digest != __ractx.v6
	})
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep24() {
	__ractx.v0.Fatalf("echoed configuration = %+v, want id=%s rev=%d digest=%s",
		__ractx.v13.Configuration, __ractx.v4, __ractx.v5.Revision, __ractx.v6)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen23() {
	__ractx._ra6af25edcStep24()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf21() {
	if __ractx._ra6af25edcCond22() {
		__ractx._ra6af25edcThen23()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond26() bool {
	return __ractx.v13.ContextDigest != __ractx.v9
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep28() {
	__ractx.v0.Fatalf("echoed context_digest = %q", __ractx.v13.ContextDigest)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen27() {
	__ractx._ra6af25edcStep28()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf25() {
	if __ractx._ra6af25edcCond26() {
		__ractx._ra6af25edcThen27()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep29() {
	__ractx.v15 = __ractx.v1.last()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond31() bool {
	return __ractx.v15.model != "config-model"
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep33() {
	__ractx.v0.Fatalf("vendor received model = %q, want config-model from the configuration", __ractx.v15.model)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen32() {
	__ractx._ra6af25edcStep33()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf30() {
	if __ractx._ra6af25edcCond31() {
		__ractx._ra6af25edcThen32()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond35() bool {
	return __ractx.v15.maxTokens != 321
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep37() {
	__ractx.v0.Fatalf("vendor received max_tokens = %d, want 321", __ractx.v15.maxTokens)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen36() {
	__ractx._ra6af25edcStep37()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf34() {
	if __ractx._ra6af25edcCond35() {
		__ractx._ra6af25edcThen36()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond39() bool {
	return __ractx.v15.temperature == nil || *__ractx.v15.temperature != 0.7
}
