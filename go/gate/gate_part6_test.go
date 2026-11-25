package gate

import "fmt"

func (__ractx *_raac6c4906Ctx) _raac6c4906Switch6() {
	__ractx._raac6c4906Case15()
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Loop5() {
	__ractx._raac6c4906Switch6()
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Range3() {
	__ractx._raac6c4906RangeValue4()
	for _, __ractx.v5 = range __ractx.t7 {
		if _raac6c4906RunLoop(1, func() {
			__ractx._raac6c4906Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Cond17() bool {
	return __ractx.v2 != 17
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Step19() {
	gateFail(gateFailArgs{t: __ractx.v0, file: "go/world/instruction.go",
		line: 55, expected: "world.Kinds() returns 17 instruction kinds",
		actual: fmt.Sprintf("actually %d kinds: %v", __ractx.v2,
			__ractx.v1),
		fix: "when adding/removing a Kind, update world.Kinds(), docs/ARCH" + "ITECTURE.md, and inverses together"})
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Then18() {
	__ractx._raac6c4906Step19()
}
func (__ractx *_raac6c4906Ctx) _raac6c4906If16() {
	if __ractx._raac6c4906Cond17() {
		__ractx._raac6c4906Then18()
	}
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Cond21() bool {
	return __ractx.v3 != 15
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Step23() {
	gateFail(gateFailArgs{t: __ractx.v0, file: "go/world/instruction.go",
		line: 55, expected: "15 fs.* atomic filesystem operations", actual: fmt.Sprintf("actually %d kinds: %v",
			__ractx.v3, __ractx.v1),
		fix: "adding/removing filesystem operations requires updating the " + "vocabulary and docs together"})
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Then22() {
	__ractx._raac6c4906Step23()
}
func (__ractx *_raac6c4906Ctx) _raac6c4906If20() {
	if __ractx._raac6c4906Cond21() {
		__ractx._raac6c4906Then22()
	}
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Cond25() bool {
	return __ractx.v4 != 2
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Step27() {
	gateFail(gateFailArgs{t: __ractx.v0, file: "go/world/instruction.go",
		line: 55, expected: "2 ext.* external effects", actual: fmt.Sprintf("actually %d kinds: %v",
			__ractx.v4, __ractx.v1), fix: "ext.effect and ext.effect_undo must come in pairs"})
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Then26() {
	__ractx._raac6c4906Step27()
}
func (__ractx *_raac6c4906Ctx) _raac6c4906If24() {
	if __ractx._raac6c4906Cond25() {
		__ractx._raac6c4906Then26()
	}
}
func (__ractx *_raac6c4906Ctx) execute() {
	__ractx._raac6c4906Step1()
	__ractx._raac6c4906Step2()
	__ractx._raac6c4906Range3()
	__ractx._raac6c4906If16()
	__ractx._raac6c4906If20()
	__ractx._raac6c4906If24()
}

var _raac6c4906Return = &struct{}{}

type _raac6c4906Loop struct {
	id        int
	breakLoop bool
}

func _raac6c4906RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
