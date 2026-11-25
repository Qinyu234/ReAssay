package world

func (__ractx *_radf8ec899Ctx) _radf8ec899Cond18() bool {
	return __ractx.v6.Forward.Kind != KindExtEffect || __ractx.v6.Inverse.Kind != KindExtEffectUndo
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step20() {
	__ractx.v0.Fatalf("kind = %s / %s", __ractx.v6.Forward.Kind, __ractx.v6.Inverse.Kind)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Then19() {
	__ractx._radf8ec899Step20()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899If17() {
	if __ractx._radf8ec899Cond18() {
		__ractx._radf8ec899Then19()
	}
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Cond22() bool {
	return __ractx.v6.Forward.Path != "" || __ractx.v6.Inverse.Path != ""
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step24() {
	__ractx.v0.Fatalf("ext.* paths should not include the world path: %q / %q",
		__ractx.v6.Forward.Path, __ractx.v6.Inverse.Path)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Then23() {
	__ractx._radf8ec899Step24()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899If21() {
	if __ractx._radf8ec899Cond22() {
		__ractx._radf8ec899Then23()
	}
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Cond26() bool {
	return __ractx.v6.Forward.Note != __ractx.v6.Inverse.Note
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step28() {
	__ractx.v0.Fatal("the Note of a forward/inverse pair must be byte-identical")
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Then27() {
	__ractx._radf8ec899Step28()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899If25() {
	if __ractx._radf8ec899Cond26() {
		__ractx._radf8ec899Then27()
	}
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step29() {
	__ractx.v7, __ractx.v4 = ParseEffect(__ractx.v6.Forward)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Cond31() bool {
	return __ractx.v4 != nil
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step33() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Then32() {
	__ractx._radf8ec899Step33()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899If30() {
	if __ractx._radf8ec899Cond31() {
		__ractx._radf8ec899Then32()
	}
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Cond35() bool {
	return __ractx.v7 != __ractx.v5
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step37() {
	__ractx.v0.Fatalf("ParseEffect = %+v, want %+v", __ractx.v7, __ractx.v5)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Then36() {
	__ractx._radf8ec899Step37()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899If34() {
	if __ractx._radf8ec899Cond35() {
		__ractx._radf8ec899Then36()
	}
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Cond39() bool {
	return __ractx.v8 != nil
}
