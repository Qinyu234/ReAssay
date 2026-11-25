package agent

import "strings"

func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Step16() {
	__ractx.v4("edit", `{"path":"a.txt","old":"a","new":"b"}`)
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Step17() {
	__ractx.v4("todo", `{"items":[{"content":"x","status":"pending"}]}`)
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Step18() {
	__ractx.v6 = []string{"read:a.txt", "write:a.txt", "edit:a.txt", "todo"}
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Cond20() bool {
	return strings.Join(__ractx.v2.calls, ",") != strings.Join(__ractx.v6, ",")
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Step22() {
	__ractx.v0.Fatalf("dispatch mismatch: %v", __ractx.v2.calls)
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Then21() {
	__ractx._ra1e79f6c6Step22()
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6If19() {
	if __ractx._ra1e79f6c6Cond20() {
		__ractx._ra1e79f6c6Then21()
	}
}
func (__ractx *_ra1e79f6c6Ctx) execute() {
	__ractx._ra1e79f6c6Step1()
	__ractx._ra1e79f6c6Step2()
	__ractx._ra1e79f6c6Step3()
	__ractx._ra1e79f6c6Step4()
	__ractx._ra1e79f6c6If5()
	__ractx._ra1e79f6c6If10()
	__ractx._ra1e79f6c6Step14()
	__ractx._ra1e79f6c6Step15()
	__ractx._ra1e79f6c6Step16()
	__ractx._ra1e79f6c6Step17()
	__ractx._ra1e79f6c6Step18()
	__ractx._ra1e79f6c6If19()
}

var _ra1e79f6c6Return = &struct{}{}

type _ra1e79f6c6Loop struct {
	id        int
	breakLoop bool
}

func _ra1e79f6c6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1e79f6c6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1e79f6c6Return {
		panic(value)
	}
}
func _ra1e79f6c6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1e79f6c6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1e79f6c6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1e79f6c6Loop)
	if !_ra1e79f6c6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1e79f6c6LoopMatches(signal _ra1e79f6c6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1e79f6c6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
