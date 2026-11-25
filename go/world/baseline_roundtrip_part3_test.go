package world

import "reflect"

func (__ractx *_ra148241e9Ctx) _ra148241e9Step43() {
	__ractx.v0.Fatal("baseline just written is missing when read back")
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Then42() {
	__ractx._ra148241e9Step43()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9If40() {
	if __ractx._ra148241e9Cond41() {
		__ractx._ra148241e9Then42()
	}
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Cond45() bool {
	return __ractx.v9 != __ractx.v6
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step47() {
	__ractx.v0.Errorf("time = %d, want %d", __ractx.v9, __ractx.v6)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Then46() {
	__ractx._ra148241e9Step47()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9If44() {
	if __ractx._ra148241e9Cond45() {
		__ractx._ra148241e9Then46()
	}
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Cond49() bool {
	return !reflect.DeepEqual(__ractx.v8.Files, __ractx.v4.Files)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step51() {
	__ractx.v0.Errorf("files = %v, want %v", __ractx.v8.Files, __ractx.v4.Files)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Then50() {
	__ractx._ra148241e9Step51()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9If48() {
	if __ractx._ra148241e9Cond49() {
		__ractx._ra148241e9Then50()
	}
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Cond53() bool {
	return len(__ractx.v11) != 64
}
func (__ractx *_ra148241e9Ctx) _ra148241e9IfInit54() {
	__ractx.v11 = __ractx.v8.Files["README.md"]
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step56() {
	__ractx.v0.Errorf("README.md digest = %q, want 64 hex characters", __ractx.v11)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Then55() {
	__ractx._ra148241e9Step56()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9If52() {
	__ractx._ra148241e9IfInit54()
	if __ractx._ra148241e9Cond53() {
		__ractx._ra148241e9Then55()
	}
}
func (__ractx *_ra148241e9Ctx) execute() {
	__ractx._ra148241e9Step1()
	__ractx._ra148241e9If2()
	__ractx._ra148241e9If7()
	__ractx._ra148241e9Step12()
	__ractx._ra148241e9If13()
	__ractx._ra148241e9Step17()
	__ractx._ra148241e9If18()
	__ractx._ra148241e9If22()
	__ractx._ra148241e9Step26()
	__ractx._ra148241e9If27()
	__ractx._ra148241e9If31()
	__ractx._ra148241e9Step35()
	__ractx._ra148241e9If36()
	__ractx._ra148241e9If40()
	__ractx._ra148241e9If44()
	__ractx._ra148241e9If48()
	__ractx._ra148241e9If52()
}

var _ra148241e9Return = &struct{}{}

type _ra148241e9Loop struct {
	id        int
	breakLoop bool
}

func _ra148241e9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
