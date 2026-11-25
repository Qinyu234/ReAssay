package kernel

func (__ractx *_racc6bee5dCtx) _racc6bee5dStep21() {
	__ractx.v0.Fatalf("content was modified after the conflict: %q", __ractx.v5)
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dThen20() {
	__ractx._racc6bee5dStep21()
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dIf17() {
	__ractx._racc6bee5dIfInit19()
	if __ractx._racc6bee5dCond18() {
		__ractx._racc6bee5dThen20()
	}
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dCond23() bool {
	return __ractx.v6 != nil
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dIfInit24() {
	_, __ractx.v6 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v2"), Digest([]byte("v1")))
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dStep26() {
	__ractx.v0.Fatalf("the correct base should succeed: %v", __ractx.v6)
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dThen25() {
	__ractx._racc6bee5dStep26()
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dIf22() {
	__ractx._racc6bee5dIfInit24()
	if __ractx._racc6bee5dCond23() {
		__ractx._racc6bee5dThen25()
	}
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dStep27() {
	__ractx.v7, __ractx.v8 = __ractx.v1.Chain().Records()
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dCond29() bool {
	return __ractx.v8 != nil
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dStep31() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dThen30() {
	__ractx._racc6bee5dStep31()
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dIf28() {
	if __ractx._racc6bee5dCond29() {
		__ractx._racc6bee5dThen30()
	}
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dCond33() bool {
	return len(__ractx.v7) != 2
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dStep35() {
	__ractx.v0.Fatalf("two successful saves should produce two records, actual %d", len(__ractx.v7))
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dThen34() {
	__ractx._racc6bee5dStep35()
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dIf32() {
	if __ractx._racc6bee5dCond33() {
		__ractx._racc6bee5dThen34()
	}
}
func (__ractx *_racc6bee5dCtx) execute() {
	__ractx._racc6bee5dStep1()
	__ractx._racc6bee5dIf2()
	__ractx._racc6bee5dIf7()
	__ractx._racc6bee5dIf12()
	__ractx._racc6bee5dIf17()
	__ractx._racc6bee5dIf22()
	__ractx._racc6bee5dStep27()
	__ractx._racc6bee5dIf28()
	__ractx._racc6bee5dIf32()
}

var _racc6bee5dReturn = &struct{}{}

type _racc6bee5dLoop struct {
	id        int
	breakLoop bool
}

func _racc6bee5dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
