package world

import "strings"

func (__ractx *_raa0498d26Ctx) _raa0498d26Step20() {
	__ractx.v0.Fatalf("chain line count = %d, want 1", len(__ractx.v6))
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Then19() {
	__ractx._raa0498d26Step20()
}
func (__ractx *_raa0498d26Ctx) _raa0498d26If17() {
	if __ractx._raa0498d26Cond18() {
		__ractx._raa0498d26Then19()
	}
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Step21() {
	__ractx.v7 = strings.Replace(__ractx.v6[0], `"call":"call_1"`, `"call":"call_2"`, 1)
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Cond23() bool {
	return __ractx.v7 == __ractx.v6[0]
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Step25() {
	__ractx.v0.Fatal("the test did not modify the call field")
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Then24() {
	__ractx._raa0498d26Step25()
}
func (__ractx *_raa0498d26Ctx) _raa0498d26If22() {
	if __ractx._raa0498d26Cond23() {
		__ractx._raa0498d26Then24()
	}
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Step26() {
	writeChainRaw(__ractx.v0, __ractx.v2, []string{__ractx.v7})
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Cond28() bool {
	return __ractx.v8 == nil
}
func (__ractx *_raa0498d26Ctx) _raa0498d26IfInit29() {
	__ractx.v8 = __ractx.v2.Verify()
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Step31() {
	__ractx.v0.Fatal("Verify still passes after tampering with call")
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Then30() {
	__ractx._raa0498d26Step31()
}
func (__ractx *_raa0498d26Ctx) _raa0498d26If27() {
	__ractx._raa0498d26IfInit29()
	if __ractx._raa0498d26Cond28() {
		__ractx._raa0498d26Then30()
	}
}
func (__ractx *_raa0498d26Ctx) execute() {
	__ractx._raa0498d26Step1()
	__ractx._raa0498d26If2()
	__ractx._raa0498d26Step6()
	__ractx._raa0498d26If7()
	__ractx._raa0498d26If11()
	__ractx._raa0498d26Step16()
	__ractx._raa0498d26If17()
	__ractx._raa0498d26Step21()
	__ractx._raa0498d26If22()
	__ractx._raa0498d26Step26()
	__ractx._raa0498d26If27()
}

var _raa0498d26Return = &struct{}{}

type _raa0498d26Loop struct {
	id        int
	breakLoop bool
}

func _raa0498d26RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa0498d26RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa0498d26Return {
		panic(value)
	}
}
