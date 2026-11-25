package world

func (__ractx *_ra87e571c7Ctx) _ra87e571c7Cond19() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step21() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Then20() {
	__ractx._ra87e571c7Step21()
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7If18() {
	if __ractx._ra87e571c7Cond19() {
		__ractx._ra87e571c7Then20()
	}
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step22() {
	__ractx.v7, __ractx.v4 = __ractx.v1.MergeExternal(__ractx.v3, __ractx.v6)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Cond24() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step26() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Then25() {
	__ractx._ra87e571c7Step26()
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7If23() {
	if __ractx._ra87e571c7Cond24() {
		__ractx._ra87e571c7Then25()
	}
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Cond28() bool {
	return _raAny(func() bool {
		return len(__ractx.v7) != 1
	}, func() bool {
		return __ractx.v7[0].Forward.Kind != KindRedirect
	}, func() bool {
		return len(__ractx.v7[0].Forward.Content) != 0
	})
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step30() {
	__ractx.v0.Fatalf("pairs = %+v, want a single empty-content redirect", __ractx.v7)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Then29() {
	__ractx._ra87e571c7Step30()
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7If27() {
	if __ractx._ra87e571c7Cond28() {
		__ractx._ra87e571c7Then29()
	}
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Cond32() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7IfInit33() {
	__ractx.v8 = __ractx.v7[0].Inverse.Apply(__ractx.v1)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step35() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Then34() {
	__ractx._ra87e571c7Step35()
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7If31() {
	__ractx._ra87e571c7IfInit33()
	if __ractx._ra87e571c7Cond32() {
		__ractx._ra87e571c7Then34()
	}
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step36() {
	__ractx.v9, __ractx.v4 = __ractx.v1.ReadBytes("p.txt")
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Cond38() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step40() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Then39() {
	__ractx._ra87e571c7Step40()
}
