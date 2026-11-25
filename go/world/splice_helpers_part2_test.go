package world

import "bytes"

func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7IfInit19() {
	__ractx.v8 = __ractx.v5.Apply(__ractx.v3)
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Step21() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v8)
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Then20() {
	__ractx._rad78c5dd7Step21()
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7If17() {
	__ractx._rad78c5dd7IfInit19()
	if __ractx._rad78c5dd7Cond18() {
		__ractx._rad78c5dd7Then20()
	}
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Step22() {
	__ractx.v9, __ractx.v6 = __ractx.v3.ReadBytes("p")
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Cond24() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Step26() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Then25() {
	__ractx._rad78c5dd7Step26()
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7If23() {
	if __ractx._rad78c5dd7Cond24() {
		__ractx._rad78c5dd7Then25()
	}
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Cond28() bool {
	return !bytes.Equal(__ractx.v9, __ractx.v1)
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Step30() {
	__ractx.v0.Fatalf("after undo = %q, want %q", __ractx.v9, __ractx.v1)
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Then29() {
	__ractx._rad78c5dd7Step30()
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7If27() {
	if __ractx._rad78c5dd7Cond28() {
		__ractx._rad78c5dd7Then29()
	}
}
func (__ractx *_rad78c5dd7Ctx) execute() {
	__ractx._rad78c5dd7Step1()
	__ractx._rad78c5dd7If2()
	__ractx._rad78c5dd7Step7()
	__ractx._rad78c5dd7If8()
	__ractx._rad78c5dd7If12()
	__ractx._rad78c5dd7If17()
	__ractx._rad78c5dd7Step22()
	__ractx._rad78c5dd7If23()
	__ractx._rad78c5dd7If27()
}

var _rad78c5dd7Return = &struct{}{}

type _rad78c5dd7Loop struct {
	id        int
	breakLoop bool
}

func _rad78c5dd7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad78c5dd7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad78c5dd7Return {
		panic(value)
	}
}
func _rad78c5dd7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad78c5dd7RecoverLoop(id, recover())
	}()
	fn()
	return
}
