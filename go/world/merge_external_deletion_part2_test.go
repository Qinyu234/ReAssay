package world

func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9RangeValue16() {
	__ractx.t16 = []string{"top.txt", "a/d.txt", "a/b/c.txt"}
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Cond19() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9IfInit20() {
	__ractx.v8 = __ractx.v1.Remove(__ractx.v7)
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Step22() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Then21() {
	__ractx._raeb8edaf9Step22()
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9If18() {
	__ractx._raeb8edaf9IfInit20()
	if __ractx._raeb8edaf9Cond19() {
		__ractx._raeb8edaf9Then21()
	}
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Loop17() {
	__ractx._raeb8edaf9If18()
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Range15() {
	__ractx._raeb8edaf9RangeValue16()
	for _, __ractx.v7 = range __ractx.t16 {
		if _raeb8edaf9RunLoop(2, func() {
			__ractx._raeb8edaf9Loop17()
		}) {
			return
		}
	}
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Step23() {
	__ractx.v9, __ractx.v6 = __ractx.v1.Capture()
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Cond25() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Step27() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Then26() {
	__ractx._raeb8edaf9Step27()
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9If24() {
	if __ractx._raeb8edaf9Cond25() {
		__ractx._raeb8edaf9Then26()
	}
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Step28() {
	__ractx.v10, __ractx.v6 = __ractx.v1.MergeExternal(__ractx.v5, __ractx.v9)
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Cond30() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Step32() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Then31() {
	__ractx._raeb8edaf9Step32()
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9If29() {
	if __ractx._raeb8edaf9Cond30() {
		__ractx._raeb8edaf9Then31()
	}
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9RangeValue34() {
	__ractx.t17 = __ractx.v10
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Step36() {
	__ractx.v11 = append(__ractx.v11, __ractx.v12.Forward.Path)
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Loop35() {
	__ractx._raeb8edaf9Step36()
}
