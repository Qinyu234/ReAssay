package kernel

func (__ractx *_raf6544002Ctx) _raf6544002Then40() {
	__ractx._raf6544002Step41()
}
func (__ractx *_raf6544002Ctx) _raf6544002If37() {
	__ractx._raf6544002IfInit39()
	if __ractx._raf6544002Cond38() {
		__ractx._raf6544002Then40()
		return
	} else {
		__ractx._raf6544002Else42()
	}
}
func (__ractx *_raf6544002Ctx) _raf6544002Cond44() bool {
	return __ractx.v11
}
func (__ractx *_raf6544002Ctx) _raf6544002Step46() {
	__ractx.v0.Fatal("a successful reconcile must not leave an interruption marker")
}
func (__ractx *_raf6544002Ctx) _raf6544002Then45() {
	__ractx._raf6544002Step46()
}
func (__ractx *_raf6544002Ctx) _raf6544002If43() {
	if __ractx._raf6544002Cond44() {
		__ractx._raf6544002Then45()
	}
}
func (__ractx *_raf6544002Ctx) _raf6544002Else42() {
	__ractx._raf6544002If43()
}
func (__ractx *_raf6544002Ctx) _raf6544002Cond48() bool {
	return __ractx.v13 != nil
}
func (__ractx *_raf6544002Ctx) _raf6544002IfInit49() {
	_, __ractx.v13 = __ractx.v1.Chain().Undo(__ractx.v1.World())
}
func (__ractx *_raf6544002Ctx) _raf6544002Step51() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v13)
}
func (__ractx *_raf6544002Ctx) _raf6544002Then50() {
	__ractx._raf6544002Step51()
}
func (__ractx *_raf6544002Ctx) _raf6544002If47() {
	__ractx._raf6544002IfInit49()
	if __ractx._raf6544002Cond48() {
		__ractx._raf6544002Then50()
	}
}
func (__ractx *_raf6544002Ctx) _raf6544002Cond53() bool {
	return __ractx.v14 != string(__ractx.v2)
}
func (__ractx *_raf6544002Ctx) _raf6544002IfInit54() {
	__ractx.v14 = mustRead(__ractx.v0, __ractx.v1, "a.txt")
}
func (__ractx *_raf6544002Ctx) _raf6544002Step56() {
	__ractx.v0.Fatalf("content after undo = %q, want %q", __ractx.v14, __ractx.v2)
}
func (__ractx *_raf6544002Ctx) _raf6544002Then55() {
	__ractx._raf6544002Step56()
}
func (__ractx *_raf6544002Ctx) _raf6544002If52() {
	__ractx._raf6544002IfInit54()
	if __ractx._raf6544002Cond53() {
		__ractx._raf6544002Then55()
	}
}
func (__ractx *_raf6544002Ctx) execute() {
	__ractx._raf6544002Step1()
	__ractx._raf6544002If2()
	__ractx._raf6544002If7()
	__ractx._raf6544002If12()
	__ractx._raf6544002Step17()
	__ractx._raf6544002If18()
	__ractx._raf6544002If22()
	__ractx._raf6544002Step26()
	__ractx._raf6544002If27()
	__ractx._raf6544002Step31()
	__ractx._raf6544002If32()
	__ractx._raf6544002If37()
	__ractx._raf6544002If47()
	__ractx._raf6544002If52()
}

var _raf6544002Return = &struct{}{}
