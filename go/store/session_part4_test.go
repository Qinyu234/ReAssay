package store

func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbThen18() {
	__ractx._ra6e8e29bbStep19()
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbIf16() {
	if __ractx._ra6e8e29bbCond17() {
		__ractx._ra6e8e29bbThen18()
	}
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbRangeValue21() {
	__ractx.t10 = []*Session{__ractx.v2, __ractx.v4}
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbCond24() bool {
	return _raAny(func() bool {
		return __ractx.v5.Header.Type != "session"
	}, func() bool {
		return __ractx.v5.Header.Version != version
	}, func() bool {
		return __ractx.v5.Header.Project !=
			ProjectKey(`/work/a`)
	}, func() bool {
		return __ractx.v5.Header.Cwd != `/work/a`
	}, func() bool {
		return __ractx.v5.Header.Provider != "deepseek"
	}, func() bool {
		return __ractx.v5.Header.Model != "flash"
	}, func() bool {
		return __ractx.v5.Header.CreatedAt == 0
	})
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbStep26() {
	__ractx.v0.Fatalf("session header is wrong: %+v", __ractx.v5.Header)
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbThen25() {
	__ractx._ra6e8e29bbStep26()
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbIf23() {
	if __ractx._ra6e8e29bbCond24() {
		__ractx._ra6e8e29bbThen25()
	}
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbLoop22() {
	__ractx._ra6e8e29bbIf23()
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbRange20() {
	__ractx._ra6e8e29bbRangeValue21()
	for _, __ractx.v5 = range __ractx.t10 {
		if _ra6e8e29bbRunLoop(1, func() {
			__ractx._ra6e8e29bbLoop22()
		}) {
			return
		}
	}
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbStep27() {
	__ractx.v6, __ractx.v3 = __ractx.v1.List()
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbCond29() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbStep31() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbThen30() {
	__ractx._ra6e8e29bbStep31()
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbIf28() {
	if __ractx._ra6e8e29bbCond29() {
		__ractx._ra6e8e29bbThen30()
	}
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbCond33() bool {
	return len(__ractx.v6) != 2
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbStep35() {
	__ractx.v0.Fatalf("database has %d sessions, want 2", len(__ractx.v6))
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbThen34() {
	__ractx._ra6e8e29bbStep35()
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbIf32() {
	if __ractx._ra6e8e29bbCond33() {
		__ractx._ra6e8e29bbThen34()
	}
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbRangeValue37() {
	__ractx.t11 = []string{__ractx.v2.ID(), __ractx.v4.ID()}
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbCond40() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbIfInit41() {
	_, __ractx.v8 = __ractx.v1.Load(__ractx.v7)
}
