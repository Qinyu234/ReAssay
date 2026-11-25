package kernel

func (__ractx *_rabadffcddCtx) _rabadffcddStep20() {
	__ractx.v0.Fatalf("a failed group must not enter the chain, but there are %d records", len(__ractx.v5))
}
func (__ractx *_rabadffcddCtx) _rabadffcddThen19() {
	__ractx._rabadffcddStep20()
}
func (__ractx *_rabadffcddCtx) _rabadffcddIf17() {
	if __ractx._rabadffcddCond18() {
		__ractx._rabadffcddThen19()
	}
}
func (__ractx *_rabadffcddCtx) _rabadffcddCond22() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rabadffcddCtx) _rabadffcddIfInit23() {
	_, __ractx.v7, __ractx.v8 = __ractx.v1.Interrupted()
}
func (__ractx *_rabadffcddCtx) _rabadffcddStep25() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_rabadffcddCtx) _rabadffcddThen24() {
	__ractx._rabadffcddStep25()
}
func (__ractx *_rabadffcddCtx) _rabadffcddIf21() {
	__ractx._rabadffcddIfInit23()
	if __ractx._rabadffcddCond22() {
		__ractx._rabadffcddThen24()
		return
	} else {
		__ractx._rabadffcddElse26()
	}
}
func (__ractx *_rabadffcddCtx) _rabadffcddCond28() bool {
	return __ractx.v7
}
func (__ractx *_rabadffcddCtx) _rabadffcddStep30() {
	__ractx.v0.Fatal("a successful rollback must not leave an interruption marker")
}
func (__ractx *_rabadffcddCtx) _rabadffcddThen29() {
	__ractx._rabadffcddStep30()
}
func (__ractx *_rabadffcddCtx) _rabadffcddIf27() {
	if __ractx._rabadffcddCond28() {
		__ractx._rabadffcddThen29()
	}
}
func (__ractx *_rabadffcddCtx) _rabadffcddElse26() {
	__ractx._rabadffcddIf27()
}
func (__ractx *_rabadffcddCtx) execute() {
	__ractx._rabadffcddStep1()
	__ractx._rabadffcddIf2()
	__ractx._rabadffcddIf7()
	__ractx._rabadffcddStep12()
	__ractx._rabadffcddIf13()
	__ractx._rabadffcddIf17()
	__ractx._rabadffcddIf21()
}

var _rabadffcddReturn = &struct{}{}

type _rabadffcddLoop struct {
	id        int
	breakLoop bool
}

func _rabadffcddRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabadffcddRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabadffcddReturn {
		panic(value)
	}
}
func _rabadffcddRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabadffcddRecoverLoop(id, recover())
	}()
	fn()
	return
}
