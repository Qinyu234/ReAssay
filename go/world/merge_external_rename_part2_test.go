package world

func (__ractx *_rac39258b6Ctx) _rac39258b6Step17() {
	__ractx.v6, __ractx.v4 = __ractx.v1.Capture()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Cond19() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step21() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Then20() {
	__ractx._rac39258b6Step21()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6If18() {
	if __ractx._rac39258b6Cond19() {
		__ractx._rac39258b6Then20()
	}
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step22() {
	__ractx.v7, __ractx.v4 = __ractx.v1.MergeExternal(__ractx.v3, __ractx.v6)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Cond24() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step26() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Then25() {
	__ractx._rac39258b6Step26()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6If23() {
	if __ractx._rac39258b6Cond24() {
		__ractx._rac39258b6Then25()
	}
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Cond28() bool {
	return len(__ractx.v7) != 1
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step30() {
	__ractx.v0.Fatalf("pairs = %d, want 1", len(__ractx.v7))
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Then29() {
	__ractx._rac39258b6Step30()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6If27() {
	if __ractx._rac39258b6Cond28() {
		__ractx._rac39258b6Then29()
	}
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step31() {
	__ractx.v8, __ractx.v9 = __ractx.v7[0].Forward, __ractx.v7[0].Inverse
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Cond33() bool {
	return _raAny(func() bool {
		return __ractx.v8.Kind != KindMv
	}, func() bool {
		return __ractx.v8.Src != "old.txt"
	}, func() bool {
		return __ractx.v8.Dst != "new.txt"
	})
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step35() {
	__ractx.v0.Fatalf("forward = %+v", __ractx.v8)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Then34() {
	__ractx._rac39258b6Step35()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6If32() {
	if __ractx._rac39258b6Cond33() {
		__ractx._rac39258b6Then34()
	}
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Cond37() bool {
	return _raAny(func() bool {
		return __ractx.v9.Kind != KindMv
	}, func() bool {
		return __ractx.v9.Src != "new.txt"
	}, func() bool {
		return __ractx.v9.Dst != "old.txt"
	})
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step39() {
	__ractx.v0.Fatalf("inverse = %+v", __ractx.v9)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Then38() {
	__ractx._rac39258b6Step39()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6If36() {
	if __ractx._rac39258b6Cond37() {
		__ractx._rac39258b6Then38()
	}
}
