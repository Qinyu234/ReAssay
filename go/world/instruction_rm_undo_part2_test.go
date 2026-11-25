package world

func (__ractx *_rad9082d77Ctx) _rad9082d77If12() {
	__ractx._rad9082d77IfInit14()
	if __ractx._rad9082d77Cond13() {
		__ractx._rad9082d77Then15()
	}
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Cond18() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rad9082d77Ctx) _rad9082d77IfInit19() {
	__ractx.v7 = __ractx.v1.WriteBytes("p", []byte("NEW\n"))
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Step21() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Then20() {
	__ractx._rad9082d77Step21()
}
func (__ractx *_rad9082d77Ctx) _rad9082d77If17() {
	__ractx._rad9082d77IfInit19()
	if __ractx._rad9082d77Cond18() {
		__ractx._rad9082d77Then20()
	}
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Cond23() bool {
	return __ractx.v1.IsHidden("p")
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Step25() {
	__ractx.v0.Fatal("marker still present after recreating a file with the same name")
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Then24() {
	__ractx._rad9082d77Step25()
}
func (__ractx *_rad9082d77Ctx) _rad9082d77If22() {
	if __ractx._rad9082d77Cond23() {
		__ractx._rad9082d77Then24()
	}
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Cond27() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rad9082d77Ctx) _rad9082d77IfInit28() {
	__ractx.v8 = __ractx.v4.Apply(__ractx.v1)
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Step30() {
	__ractx.v0.Fatalf("undo rm: %v", __ractx.v8)
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Then29() {
	__ractx._rad9082d77Step30()
}
func (__ractx *_rad9082d77Ctx) _rad9082d77If26() {
	__ractx._rad9082d77IfInit28()
	if __ractx._rad9082d77Cond27() {
		__ractx._rad9082d77Then29()
	}
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Step31() {
	__ractx.v9, __ractx.v5 = __ractx.v1.ReadBytes("p")
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Cond33() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Step35() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Then34() {
	__ractx._rad9082d77Step35()
}
func (__ractx *_rad9082d77Ctx) _rad9082d77If32() {
	if __ractx._rad9082d77Cond33() {
		__ractx._rad9082d77Then34()
	}
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Cond37() bool {
	return string(__ractx.v9) != "original\n"
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Step39() {
	__ractx.v0.Fatalf("after undo = %q, want %q", __ractx.v9, "original\n")
}
