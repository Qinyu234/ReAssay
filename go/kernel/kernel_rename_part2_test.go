package kernel

import "reassay/world"

func (__ractx *_rab144687eCtx) _rab144687eStep20() {
	__ractx.v0.Fatalf("content after rename = %q", __ractx.v5)
}
func (__ractx *_rab144687eCtx) _rab144687eThen19() {
	__ractx._rab144687eStep20()
}
func (__ractx *_rab144687eCtx) _rab144687eIf16() {
	__ractx._rab144687eIfInit18()
	if __ractx._rab144687eCond17() {
		__ractx._rab144687eThen19()
	}
}
func (__ractx *_rab144687eCtx) _rab144687eCond22() bool {
	return __ractx.v7 != nil || __ractx.v6
}
func (__ractx *_rab144687eCtx) _rab144687eIfInit23() {
	__ractx.v6, __ractx.v7 = __ractx.v1.World().ExistsFile("a.txt")
}
func (__ractx *_rab144687eCtx) _rab144687eStep25() {
	__ractx.v0.Fatalf("old path still exists: %v %v", __ractx.v6, __ractx.v7)
}
func (__ractx *_rab144687eCtx) _rab144687eThen24() {
	__ractx._rab144687eStep25()
}
func (__ractx *_rab144687eCtx) _rab144687eIf21() {
	__ractx._rab144687eIfInit23()
	if __ractx._rab144687eCond22() {
		__ractx._rab144687eThen24()
	}
}
func (__ractx *_rab144687eCtx) _rab144687eStep26() {
	__ractx.v8, __ractx.v4 = __ractx.v1.Chain().Records()
}
func (__ractx *_rab144687eCtx) _rab144687eCond28() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rab144687eCtx) _rab144687eStep30() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rab144687eCtx) _rab144687eThen29() {
	__ractx._rab144687eStep30()
}
func (__ractx *_rab144687eCtx) _rab144687eIf27() {
	if __ractx._rab144687eCond28() {
		__ractx._rab144687eThen29()
	}
}
func (__ractx *_rab144687eCtx) _rab144687eStep31() {
	__ractx.v9 = __ractx.v8[len(__ractx.v8)-1].Pairs[0]
}
func (__ractx *_rab144687eCtx) _rab144687eCond33() bool {
	return _raAny(func() bool {
		return __ractx.v9.Forward.Kind != world.KindMv
	}, func() bool {
		return __ractx.v9.Forward.Src != "a.txt"
	}, func() bool {
		return __ractx.v9.Forward.Dst != "b.txt"
	})
}
func (__ractx *_rab144687eCtx) _rab144687eStep35() {
	__ractx.v0.Fatalf("forward op is not an a→b mv: %+v", __ractx.v9.Forward)
}
func (__ractx *_rab144687eCtx) _rab144687eThen34() {
	__ractx._rab144687eStep35()
}
func (__ractx *_rab144687eCtx) _rab144687eIf32() {
	if __ractx._rab144687eCond33() {
		__ractx._rab144687eThen34()
	}
}
func (__ractx *_rab144687eCtx) _rab144687eCond37() bool {
	return _raAny(func() bool {
		return __ractx.v9.Inverse.Kind != world.KindMv
	}, func() bool {
		return __ractx.v9.Inverse.Src != "b.txt"
	}, func() bool {
		return __ractx.v9.Inverse.Dst != "a.txt"
	})
}
func (__ractx *_rab144687eCtx) _rab144687eStep39() {
	__ractx.v0.Fatalf("inverse did not restore the original path: %+v", __ractx.v9.Inverse)
}
func (__ractx *_rab144687eCtx) _rab144687eThen38() {
	__ractx._rab144687eStep39()
}
func (__ractx *_rab144687eCtx) _rab144687eIf36() {
	if __ractx._rab144687eCond37() {
		__ractx._rab144687eThen38()
	}
}
