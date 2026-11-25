package bash

func (__ractx *_ra8e25f30bCtx) _ra8e25f30bStep26() {
	__ractx.v0.Fatalf("cwd = %q, want mount point %q", __ractx.v6, __ractx.v2.Path())
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bThen25() {
	__ractx._ra8e25f30bStep26()
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bIf23() {
	if __ractx._ra8e25f30bCond24() {
		__ractx._ra8e25f30bThen25()
	}
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bStep27() {
	_, __ractx.v6, _, __ractx.v7 = runNamespace(__ractx.v0, __ractx.v1, __ractx.v2, __ractx.v6, "cd ../../.. ; pwd")
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bCond29() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bStep31() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bThen30() {
	__ractx._ra8e25f30bStep31()
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bIf28() {
	if __ractx._ra8e25f30bCond29() {
		__ractx._ra8e25f30bThen30()
	}
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bCond33() bool {
	return __ractx.v6 != "/"
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bStep35() {
	__ractx.v0.Fatalf("cwd = %q, want /", __ractx.v6)
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bThen34() {
	__ractx._ra8e25f30bStep35()
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bIf32() {
	if __ractx._ra8e25f30bCond33() {
		__ractx._ra8e25f30bThen34()
	}
}
func (__ractx *_ra8e25f30bCtx) execute() {
	__ractx._ra8e25f30bStep1()
	__ractx._ra8e25f30bStep2()
	__ractx._ra8e25f30bIf3()
	__ractx._ra8e25f30bIf8()
	__ractx._ra8e25f30bIf13()
	__ractx._ra8e25f30bStep18()
	__ractx._ra8e25f30bIf19()
	__ractx._ra8e25f30bIf23()
	__ractx._ra8e25f30bStep27()
	__ractx._ra8e25f30bIf28()
	__ractx._ra8e25f30bIf32()
}

var _ra8e25f30bReturn = &struct{}{}

type _ra8e25f30bLoop struct {
	id        int
	breakLoop bool
}

func _ra8e25f30bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8e25f30bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8e25f30bReturn {
		panic(value)
	}
}
func _ra8e25f30bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8e25f30bRecoverLoop(id, recover())
	}()
	fn()
	return
}
