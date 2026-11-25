package store

func (__ractx *_rabbfe11bbCtx) _rabbfe11bbCond19() bool {
	return _raAny(func() bool {
		return __ractx.v6 != __ractx.v2.ID()
	}, func() bool {
		return __ractx.v7 != __ractx.v2.ID()
	}, func() bool {
		return __ractx.v8 != 1
	}, func() bool {
		return __ractx.v9 != "subagent"
	})
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbIfInit20() {
	__ractx.v6, __ractx.v7, __ractx.v8, __ractx.v9 = metaRow(__ractx.v0, __ractx.v1, __ractx.v4.ID())
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep22() {
	__ractx.v0.Fatalf("child session meta = %q %q %d %q", __ractx.v6, __ractx.v7, __ractx.v8, __ractx.v9)
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbThen21() {
	__ractx._rabbfe11bbStep22()
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbIf18() {
	__ractx._rabbfe11bbIfInit20()
	if __ractx._rabbfe11bbCond19() {
		__ractx._rabbfe11bbThen21()
	}
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbCond24() bool {
	return _raAny(func() bool {
		return __ractx.v10 != __ractx.v4.ID()
	}, func() bool {
		return __ractx.v11 !=
			__ractx.v2.ID()
	}, func() bool {
		return __ractx.v12 != 2
	}, func() bool {
		return __ractx.v13 != "subagent"
	})
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbIfInit25() {
	__ractx.v10, __ractx.v11, __ractx.v12, __ractx.v13 = metaRow(__ractx.v0, __ractx.v1, __ractx.v5.ID())
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep27() {
	__ractx.v0.Fatalf("grandchild session meta = %q %q %d %q", __ractx.v10, __ractx.v11, __ractx.v12, __ractx.v13)
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbThen26() {
	__ractx._rabbfe11bbStep27()
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbIf23() {
	__ractx._rabbfe11bbIfInit25()
	if __ractx._rabbfe11bbCond24() {
		__ractx._rabbfe11bbThen26()
	}
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbRangeValue29() {
	__ractx.t21 = []*Session{__ractx.v4, __ractx.v5}
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep31() {
	__ractx.v15, __ractx.v16 = __ractx.v1.Load(__ractx.v14.ID())
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbCond33() bool {
	return __ractx.v16 != nil
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep35() {
	__ractx.v0.Fatal(__ractx.v16)
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbThen34() {
	__ractx._rabbfe11bbStep35()
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbIf32() {
	if __ractx._rabbfe11bbCond33() {
		__ractx._rabbfe11bbThen34()
	}
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep36() {
	assertLineage(assertLineageArgs{t: __ractx.v0,
		header: __ractx.v15.Header, parent: __ractx.v14.Header.Parent,
		root: __ractx.v2.ID(), depth: __ractx.v14.Header.Depth, kind: "subagent"})
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbLoop30() {
	__ractx._rabbfe11bbStep31()
	__ractx._rabbfe11bbIf32()
	__ractx._rabbfe11bbStep36()
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbRange28() {
	__ractx._rabbfe11bbRangeValue29()
	for _, __ractx.v14 = range __ractx.t21 {
		if _rabbfe11bbRunLoop(1, func() {
			__ractx._rabbfe11bbLoop30()
		}) {
			return
		}
	}
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep37() {
	__ractx.v17, __ractx.v3 = __ractx.v1.List()
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbCond39() bool {
	return __ractx.v3 != nil
}
