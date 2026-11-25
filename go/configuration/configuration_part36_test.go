package configuration_test

func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIf27() {
	__ractx._ra9dc4ba1aIfInit29()
	if __ractx._ra9dc4ba1aCond28() {
		__ractx._ra9dc4ba1aThen30()
	}
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aCond33() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIfInit34() {
	__ractx.v9 = __ractx.v2.Reload()
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep36() {
	__ractx.v0.Fatalf("Reload missing: %v", __ractx.v9)
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aThen35() {
	__ractx._ra9dc4ba1aStep36()
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIf32() {
	__ractx._ra9dc4ba1aIfInit34()
	if __ractx._ra9dc4ba1aCond33() {
		__ractx._ra9dc4ba1aThen35()
	}
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep37() {
	__ractx.v6, __ractx.v7 = __ractx.v2.List()
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aCond39() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep41() {
	__ractx.v0.Fatalf("List after missing Reload: %v", __ractx.v7)
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aThen40() {
	__ractx._ra9dc4ba1aStep41()
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIf38() {
	if __ractx._ra9dc4ba1aCond39() {
		__ractx._ra9dc4ba1aThen40()
	}
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aCond43() bool {
	return len(__ractx.v6) != 0
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aStep45() {
	__ractx.v0.Fatalf("list after missing Reload = %+v", __ractx.v6)
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aThen44() {
	__ractx._ra9dc4ba1aStep45()
}
func (__ractx *_ra9dc4ba1aCtx) _ra9dc4ba1aIf42() {
	if __ractx._ra9dc4ba1aCond43() {
		__ractx._ra9dc4ba1aThen44()
	}
}
func (__ractx *_ra9dc4ba1aCtx) execute() {
	__ractx._ra9dc4ba1aStep1()
	__ractx._ra9dc4ba1aStep2()
	__ractx._ra9dc4ba1aIf3()
	__ractx._ra9dc4ba1aIf8()
	__ractx._ra9dc4ba1aIf13()
	__ractx._ra9dc4ba1aStep18()
	__ractx._ra9dc4ba1aIf19()
	__ractx._ra9dc4ba1aIf23()
	__ractx._ra9dc4ba1aIf27()
	__ractx._ra9dc4ba1aIf32()
	__ractx._ra9dc4ba1aStep37()
	__ractx._ra9dc4ba1aIf38()
	__ractx._ra9dc4ba1aIf42()
}

var _ra9dc4ba1aReturn = &struct{}{}

type _ra9dc4ba1aLoop struct {
	id        int
	breakLoop bool
}

func _ra9dc4ba1aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
