package configuration_test

import "reflect"

func (__ractx *_ra890d4149Ctx) _ra890d4149Cond20() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Step22() {
	__ractx.v0.Fatalf("List: %v", __ractx.v5)
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Then21() {
	__ractx._ra890d4149Step22()
}
func (__ractx *_ra890d4149Ctx) _ra890d4149If19() {
	if __ractx._ra890d4149Cond20() {
		__ractx._ra890d4149Then21()
	}
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Cond24() bool {
	return len(__ractx.v8) != 1 || __ractx.v8[0].ID != __ractx.v3.ID
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Step26() {
	__ractx.v0.Fatalf("list after failed Reload = %+v", __ractx.v8)
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Then25() {
	__ractx._ra890d4149Step26()
}
func (__ractx *_ra890d4149Ctx) _ra890d4149If23() {
	if __ractx._ra890d4149Cond24() {
		__ractx._ra890d4149Then25()
	}
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Step27() {
	__ractx.v9, __ractx.v10, __ractx.v5 = __ractx.v2.Get(__ractx.v3.ID)
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Cond29() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Step31() {
	__ractx.v0.Fatalf("Get after failed Reload: %v", __ractx.v5)
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Then30() {
	__ractx._ra890d4149Step31()
}
func (__ractx *_ra890d4149Ctx) _ra890d4149If28() {
	if __ractx._ra890d4149Cond29() {
		__ractx._ra890d4149Then30()
	}
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Cond33() bool {
	return !reflect.DeepEqual(__ractx.v9, __ractx.v3) || !reflect.DeepEqual(__ractx.v10, __ractx.v4)
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Step35() {
	__ractx.v0.Fatalf("state after failed Reload = %+v / %+v", __ractx.v9, __ractx.v10)
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Then34() {
	__ractx._ra890d4149Step35()
}
func (__ractx *_ra890d4149Ctx) _ra890d4149If32() {
	if __ractx._ra890d4149Cond33() {
		__ractx._ra890d4149Then34()
	}
}
func (__ractx *_ra890d4149Ctx) execute() {
	__ractx._ra890d4149Step1()
	__ractx._ra890d4149Step2()
	__ractx._ra890d4149Step3()
	__ractx._ra890d4149If4()
	__ractx._ra890d4149If8()
	__ractx._ra890d4149If13()
	__ractx._ra890d4149Step18()
	__ractx._ra890d4149If19()
	__ractx._ra890d4149If23()
	__ractx._ra890d4149Step27()
	__ractx._ra890d4149If28()
	__ractx._ra890d4149If32()
}

var _ra890d4149Return = &struct{}{}

type _ra890d4149Loop struct {
	id        int
	breakLoop bool
}

func _ra890d4149RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
