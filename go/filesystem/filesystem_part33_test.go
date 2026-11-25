package filesystem

func (__ractx *_raf5dca181Ctx) _raf5dca181If22() {
	__ractx._raf5dca181IfInit24()
	if __ractx._raf5dca181Cond23() {
		__ractx._raf5dca181Then25()
	}
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Cond28() bool {
	return __ractx.v7 != "three\n"
}
func (__ractx *_raf5dca181Ctx) _raf5dca181IfInit29() {
	__ractx.v7 = runScript(__ractx.v0, __ractx.v1, "tail -n 1 a.txt").Output
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Step31() {
	__ractx.v0.Fatalf("tail = %q", __ractx.v7)
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Then30() {
	__ractx._raf5dca181Step31()
}
func (__ractx *_raf5dca181Ctx) _raf5dca181If27() {
	__ractx._raf5dca181IfInit29()
	if __ractx._raf5dca181Cond28() {
		__ractx._raf5dca181Then30()
	}
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Cond33() bool {
	return __ractx.v8 != "3\n"
}
func (__ractx *_raf5dca181Ctx) _raf5dca181IfInit34() {
	__ractx.v8 = runScript(__ractx.v0, __ractx.v1, "wc -l a.txt").Output
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Step36() {
	__ractx.v0.Fatalf("wc -l = %q", __ractx.v8)
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Then35() {
	__ractx._raf5dca181Step36()
}
func (__ractx *_raf5dca181Ctx) _raf5dca181If32() {
	__ractx._raf5dca181IfInit34()
	if __ractx._raf5dca181Cond33() {
		__ractx._raf5dca181Then35()
	}
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Cond38() bool {
	return __ractx.v9 != "3 3 14\n"
}
func (__ractx *_raf5dca181Ctx) _raf5dca181IfInit39() {
	__ractx.v9 = runScript(__ractx.v0, __ractx.v1, "wc a.txt").Output
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Step41() {
	__ractx.v0.Fatalf("wc = %q", __ractx.v9)
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Then40() {
	__ractx._raf5dca181Step41()
}
func (__ractx *_raf5dca181Ctx) _raf5dca181If37() {
	__ractx._raf5dca181IfInit39()
	if __ractx._raf5dca181Cond38() {
		__ractx._raf5dca181Then40()
	}
}
func (__ractx *_raf5dca181Ctx) execute() {
	__ractx._raf5dca181Step1()
	__ractx._raf5dca181If2()
	__ractx._raf5dca181If7()
	__ractx._raf5dca181If12()
	__ractx._raf5dca181If17()
	__ractx._raf5dca181If22()
	__ractx._raf5dca181If27()
	__ractx._raf5dca181If32()
	__ractx._raf5dca181If37()
}

var _raf5dca181Return = &struct{}{}

type _raf5dca181Loop struct {
	id        int
	breakLoop bool
}

func _raf5dca181RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
