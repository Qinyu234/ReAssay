package configuration_test

func (__ractx *_ra7917ec1bCtx) _ra7917ec1bIf27() {
	__ractx._ra7917ec1bIfInit29()
	if __ractx._ra7917ec1bCond28() {
		__ractx._ra7917ec1bThen30()
	}
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep32() {
	__ractx.v10, __ractx.v4 = __ractx.v2.Revision(__ractx.v3.ID, 2)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bCond34() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep36() {
	__ractx.v0.Fatalf("Revision 2 after Reload: %v", __ractx.v4)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bThen35() {
	__ractx._ra7917ec1bStep36()
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bIf33() {
	if __ractx._ra7917ec1bCond34() {
		__ractx._ra7917ec1bThen35()
	}
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bCond38() bool {
	return _raAny(func() bool {
		return __ractx.v10.Model != "gpt-z"
	}, func() bool {
		return len(__ractx.v10.Instructions) !=
			1
	}, func() bool {
		return __ractx.v10.Instructions[0] != "instruction_remote"
	})
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep40() {
	__ractx.v0.Fatalf("reloaded revision 2 = %+v", __ractx.v10)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bThen39() {
	__ractx._ra7917ec1bStep40()
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bIf37() {
	if __ractx._ra7917ec1bCond38() {
		__ractx._ra7917ec1bThen39()
	}
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep41() {
	__ractx.v11, __ractx.v12, __ractx.v4 = __ractx.v2.Get(__ractx.v3.ID)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bCond43() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep45() {
	__ractx.v0.Fatalf("Get after Reload: %v", __ractx.v4)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bThen44() {
	__ractx._ra7917ec1bStep45()
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bIf42() {
	if __ractx._ra7917ec1bCond43() {
		__ractx._ra7917ec1bThen44()
	}
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bCond47() bool {
	return __ractx.v11.LatestRevision != 2 || __ractx.v12.Revision != 2
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep49() {
	__ractx.v0.Fatalf("latest after Reload = %+v / %+v", __ractx.v11, __ractx.v12)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bThen48() {
	__ractx._ra7917ec1bStep49()
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bIf46() {
	if __ractx._ra7917ec1bCond47() {
		__ractx._ra7917ec1bThen48()
	}
}
