package world

func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eCond15() bool {
	return len(__ractx.v5) != len(__ractx.v6)
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eStep17() {
	__ractx.v0.Fatalf("digest input keys %v do not match record keys %v", __ractx.v6, __ractx.v5)
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eThen16() {
	__ractx._ra1a2ab21eStep17()
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eIf14() {
	if __ractx._ra1a2ab21eCond15() {
		__ractx._ra1a2ab21eThen16()
	}
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eRangeValue19() {
	__ractx.t9 = __ractx.v5
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eCond22() bool {
	return !__ractx.v6[__ractx.v7]
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eStep24() {
	__ractx.v0.Fatalf("digest input is missing record field %q (keys %v)", __ractx.v7, __ractx.v6)
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eThen23() {
	__ractx._ra1a2ab21eStep24()
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eIf21() {
	if __ractx._ra1a2ab21eCond22() {
		__ractx._ra1a2ab21eThen23()
	}
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eLoop20() {
	__ractx._ra1a2ab21eIf21()
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eRange18() {
	__ractx._ra1a2ab21eRangeValue19()
	for __ractx.v7 = range __ractx.t9 {
		if _ra1a2ab21eRunLoop(1, func() {
			__ractx._ra1a2ab21eLoop20()
		}) {
			return
		}
	}
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eCond26() bool {
	return __ractx.v6["hash"]
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eStep28() {
	__ractx.v0.Fatal("digest input must not contain the hash field")
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eThen27() {
	__ractx._ra1a2ab21eStep28()
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eIf25() {
	if __ractx._ra1a2ab21eCond26() {
		__ractx._ra1a2ab21eThen27()
	}
}
func (__ractx *_ra1a2ab21eCtx) execute() {
	__ractx._ra1a2ab21eStep1()
	__ractx._ra1a2ab21eIf2()
	__ractx._ra1a2ab21eStep6()
	__ractx._ra1a2ab21eIf7()
	__ractx._ra1a2ab21eStep11()
	__ractx._ra1a2ab21eStep12()
	__ractx._ra1a2ab21eStep13()
	__ractx._ra1a2ab21eIf14()
	__ractx._ra1a2ab21eRange18()
	__ractx._ra1a2ab21eIf25()
}

var _ra1a2ab21eReturn = &struct{}{}

type _ra1a2ab21eLoop struct {
	id        int
	breakLoop bool
}

func _ra1a2ab21eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
