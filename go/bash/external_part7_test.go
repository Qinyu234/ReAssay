package bash

func (__ractx *_raf40752f5Ctx) _raf40752f5Step10() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Then9() {
	__ractx._raf40752f5Step10()
}
func (__ractx *_raf40752f5Ctx) _raf40752f5If7() {
	if __ractx._raf40752f5Cond8() {
		__ractx._raf40752f5Then9()
	}
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Cond12() bool {
	return len(__ractx.v3) != 0
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Step14() {
	__ractx.v0.Fatalf("links exist in an empty world: %v", __ractx.v3)
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Then13() {
	__ractx._raf40752f5Step14()
}
func (__ractx *_raf40752f5Ctx) _raf40752f5If11() {
	if __ractx._raf40752f5Cond12() {
		__ractx._raf40752f5Then13()
	}
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Step15() {
	makeLink(__ractx.v0, __ractx.v1, "evil-link")
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Step16() {
	__ractx.v3, __ractx.v2 = scanLinks(__ractx.v1)
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Cond18() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Step20() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Then19() {
	__ractx._raf40752f5Step20()
}
func (__ractx *_raf40752f5Ctx) _raf40752f5If17() {
	if __ractx._raf40752f5Cond18() {
		__ractx._raf40752f5Then19()
	}
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Cond22() bool {
	return len(__ractx.v3) != 1 || __ractx.v3[0] != "evil-link"
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Step24() {
	__ractx.v0.Fatalf("links = %v, want [evil-link]", __ractx.v3)
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Then23() {
	__ractx._raf40752f5Step24()
}
func (__ractx *_raf40752f5Ctx) _raf40752f5If21() {
	if __ractx._raf40752f5Cond22() {
		__ractx._raf40752f5Then23()
	}
}
func (__ractx *_raf40752f5Ctx) execute() {
	__ractx._raf40752f5Step1()
	__ractx._raf40752f5If2()
	__ractx._raf40752f5Step6()
	__ractx._raf40752f5If7()
	__ractx._raf40752f5If11()
	__ractx._raf40752f5Step15()
	__ractx._raf40752f5Step16()
	__ractx._raf40752f5If17()
	__ractx._raf40752f5If21()
}

var _raf40752f5Return = &struct{}{}

type _raf40752f5Loop struct {
	id        int
	breakLoop bool
}

func _raf40752f5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
