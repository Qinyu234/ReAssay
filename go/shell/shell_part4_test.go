package shell

import "strings"

func (__ractx *_ra57cf70dbCtx) _ra57cf70dbIf10() {
	if __ractx._ra57cf70dbCond11() {
		__ractx._ra57cf70dbThen12()
	}
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbCond15() bool {
	return __ractx.v1.name != ""
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbStep17() {
	__ractx.v0.Fatalf("no program should be launched, but %q was launched", __ractx.v1.name)
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbThen16() {
	__ractx._ra57cf70dbStep17()
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbIf14() {
	if __ractx._ra57cf70dbCond15() {
		__ractx._ra57cf70dbThen16()
	}
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbCond19() bool {
	return !strings.Contains(__ractx.v3.Error(), "http://127.0.0.1:1/")
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbStep21() {
	__ractx.v0.Fatalf("the error must include the URL, got: %v", __ractx.v3)
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbThen20() {
	__ractx._ra57cf70dbStep21()
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbIf18() {
	if __ractx._ra57cf70dbCond19() {
		__ractx._ra57cf70dbThen20()
	}
}
func (__ractx *_ra57cf70dbCtx) execute() {
	__ractx._ra57cf70dbStep1()
	__ractx._ra57cf70dbStep2()
	__ractx._ra57cf70dbStep3()
	__ractx._ra57cf70dbStep4()
	__ractx._ra57cf70dbStep5()
	__ractx._ra57cf70dbIf6()
	__ractx._ra57cf70dbIf10()
	__ractx._ra57cf70dbIf14()
	__ractx._ra57cf70dbIf18()
}

var _ra57cf70dbReturn = &struct{}{}

type _ra57cf70dbLoop struct {
	id        int
	breakLoop bool
}

func _ra57cf70dbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra57cf70dbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra57cf70dbReturn {
		panic(value)
	}
}
func _ra57cf70dbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra57cf70dbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra57cf70dbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra57cf70dbLoop)
	if !_ra57cf70dbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra57cf70dbLoopMatches(signal _ra57cf70dbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
