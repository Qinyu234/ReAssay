package perm

func (__ractx *_ra7a24114bCtx) _ra7a24114bThen11() {
	__ractx._ra7a24114bStep12()
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bIf8() {
	__ractx._ra7a24114bIfInit10()
	if __ractx._ra7a24114bCond9() {
		__ractx._ra7a24114bThen11()
	}
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bStep13() {
	__ractx.v2 = testOptions()
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bStep14() {
	__ractx.v2.Scope.PathPrefix = "src/../lib"
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bCond16() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bIfInit17() {
	_, __ractx.v4 = Grant(__ractx.v2)
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bStep19() {
	__ractx.v0.Fatal("a path prefix containing .. should be rejected")
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bThen18() {
	__ractx._ra7a24114bStep19()
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bIf15() {
	__ractx._ra7a24114bIfInit17()
	if __ractx._ra7a24114bCond16() {
		__ractx._ra7a24114bThen18()
	}
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bStep20() {
	__ractx.v2 = testOptions()
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bStep21() {
	__ractx.v2.Scope.PathPrefix = "src/"
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bCond23() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bIfInit24() {
	_, __ractx.v5 = Grant(__ractx.v2)
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bStep26() {
	__ractx.v0.Fatalf("a trailing slash should be normalized: %v", __ractx.v5)
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bThen25() {
	__ractx._ra7a24114bStep26()
}
func (__ractx *_ra7a24114bCtx) _ra7a24114bIf22() {
	__ractx._ra7a24114bIfInit24()
	if __ractx._ra7a24114bCond23() {
		__ractx._ra7a24114bThen25()
	}
}
func (__ractx *_ra7a24114bCtx) execute() {
	__ractx._ra7a24114bIf1()
	__ractx._ra7a24114bStep6()
	__ractx._ra7a24114bStep7()
	__ractx._ra7a24114bIf8()
	__ractx._ra7a24114bStep13()
	__ractx._ra7a24114bStep14()
	__ractx._ra7a24114bIf15()
	__ractx._ra7a24114bStep20()
	__ractx._ra7a24114bStep21()
	__ractx._ra7a24114bIf22()
}

var _ra7a24114bReturn = &struct{}{}

type _ra7a24114bLoop struct {
	id        int
	breakLoop bool
}

func _ra7a24114bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
