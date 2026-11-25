package persona

func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond34() bool {
	return _raAny(func() bool {
		return len(__ractx.v8.Skills) != 2
	}, func() bool {
		return __ractx.v8.Skills[0].ID != "alpha"
	}, func() bool {
		return __ractx.v8.Skills[1].ID != "beta"
	})
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step36() {
	__ractx.v0.Fatalf("skill order = %+v", __ractx.v8.Skills)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then35() {
	__ractx._ra983c2bb6Step36()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If33() {
	if __ractx._ra983c2bb6Cond34() {
		__ractx._ra983c2bb6Then35()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond38() bool {
	return _raAny(func() bool {
		return len(__ractx.v8.Instructions) != 2
	}, func() bool {
		return __ractx.v8.Instructions[0] !=
			"alpha instructions"
	}, func() bool {
		return __ractx.v8.Instructions[1] != "beta instructions"
	})
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step40() {
	__ractx.v0.Fatalf("skill instruction order = %+v", __ractx.v8.Instructions)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then39() {
	__ractx._ra983c2bb6Step40()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If37() {
	if __ractx._ra983c2bb6Cond38() {
		__ractx._ra983c2bb6Then39()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step41() {
	__ractx.v10 = []string{"read", "bash", "todo"}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond43() bool {
	return len(__ractx.v8.Tools) != len(__ractx.v10)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step45() {
	__ractx.v0.Fatalf("tools = %+v", __ractx.v8.Tools)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then44() {
	__ractx._ra983c2bb6Step45()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If42() {
	if __ractx._ra983c2bb6Cond43() {
		__ractx._ra983c2bb6Then44()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6RangeValue47() {
	__ractx.t19 = __ractx.v10
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond50() bool {
	return __ractx.v8.Tools[__ractx.v11] != __ractx.v12
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step52() {
	__ractx.v0.Fatalf("tool %d = %q, want %q", __ractx.v11, __ractx.v8.Tools[__ractx.v11], __ractx.v12)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then51() {
	__ractx._ra983c2bb6Step52()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If49() {
	if __ractx._ra983c2bb6Cond50() {
		__ractx._ra983c2bb6Then51()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Loop48() {
	__ractx._ra983c2bb6If49()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Range46() {
	__ractx._ra983c2bb6RangeValue47()
	for __ractx.v11, __ractx.v12 = range __ractx.t19 {
		if _ra983c2bb6RunLoop(1, func() {
			__ractx._ra983c2bb6Loop48()
		}) {
			return
		}
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond54() bool {
	return len(__ractx.v8.Digest) != 64
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step56() {
	__ractx.v0.Fatalf("digest length = %d", len(__ractx.v8.Digest))
}
