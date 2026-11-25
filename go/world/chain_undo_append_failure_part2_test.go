package world

func (__ractx *_ra5084949bCtx) _ra5084949bStep20() {
	__ractx.v0.Fatalf("a.txt after rollback = %q, want old", __ractx.v5)
}
func (__ractx *_ra5084949bCtx) _ra5084949bThen19() {
	__ractx._ra5084949bStep20()
}
func (__ractx *_ra5084949bCtx) _ra5084949bIf17() {
	if __ractx._ra5084949bCond18() {
		__ractx._ra5084949bThen19()
	}
}
func (__ractx *_ra5084949bCtx) _ra5084949bStep21() {
	__ractx.v6, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_ra5084949bCtx) _ra5084949bCond23() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra5084949bCtx) _ra5084949bStep25() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra5084949bCtx) _ra5084949bThen24() {
	__ractx._ra5084949bStep25()
}
func (__ractx *_ra5084949bCtx) _ra5084949bIf22() {
	if __ractx._ra5084949bCond23() {
		__ractx._ra5084949bThen24()
	}
}
func (__ractx *_ra5084949bCtx) _ra5084949bCond27() bool {
	return len(__ractx.v6) != 1
}
func (__ractx *_ra5084949bCtx) _ra5084949bStep29() {
	__ractx.v0.Fatalf("chain has %d records, want only the original 1", len(__ractx.v6))
}
func (__ractx *_ra5084949bCtx) _ra5084949bThen28() {
	__ractx._ra5084949bStep29()
}
func (__ractx *_ra5084949bCtx) _ra5084949bIf26() {
	if __ractx._ra5084949bCond27() {
		__ractx._ra5084949bThen28()
	}
}
func (__ractx *_ra5084949bCtx) _ra5084949bStep30() {
	assertNoPending(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra5084949bCtx) execute() {
	__ractx._ra5084949bStep1()
	__ractx._ra5084949bIf2()
	__ractx._ra5084949bStep6()
	__ractx._ra5084949bIf7()
	__ractx._ra5084949bStep12()
	__ractx._ra5084949bIf13()
	__ractx._ra5084949bIf17()
	__ractx._ra5084949bStep21()
	__ractx._ra5084949bIf22()
	__ractx._ra5084949bIf26()
	__ractx._ra5084949bStep30()
}

var _ra5084949bReturn = &struct{}{}

type _ra5084949bLoop struct {
	id        int
	breakLoop bool
}

func _ra5084949bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5084949bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5084949bReturn {
		panic(value)
	}
}
func _ra5084949bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5084949bRecoverLoop(id, recover())
	}()
	fn()
	return
}
