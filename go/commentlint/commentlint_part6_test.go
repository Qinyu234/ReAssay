package commentlint

import (
	"strings"
	"unicode/utf8"
)

func (__ractx *_ra57379071Ctx) _ra57379071Then10() {
	__ractx._ra57379071Step11()
}
func (__ractx *_ra57379071Ctx) _ra57379071If8() {
	if __ractx._ra57379071Cond9() {
		__ractx._ra57379071Then10()
	}
}
func (__ractx *_ra57379071Ctx) _ra57379071Cond13() bool {
	return utf8.RuneCountInString(__ractx.v2[0].Text) != 160
}
func (__ractx *_ra57379071Ctx) _ra57379071Step15() {
	__ractx.v0.Fatalf("text length should be capped at 160 runes, got %d", utf8.RuneCountInString(__ractx.v2[0].Text))
}
func (__ractx *_ra57379071Ctx) _ra57379071Then14() {
	__ractx._ra57379071Step15()
}
func (__ractx *_ra57379071Ctx) _ra57379071If12() {
	if __ractx._ra57379071Cond13() {
		__ractx._ra57379071Then14()
	}
}
func (__ractx *_ra57379071Ctx) _ra57379071Cond17() bool {
	return strings.Contains(__ractx.v2[0].Text, "\n")
}
func (__ractx *_ra57379071Ctx) _ra57379071Step19() {
	__ractx.v0.Fatalf("text should not contain a newline: %q", __ractx.v2[0].Text)
}
func (__ractx *_ra57379071Ctx) _ra57379071Then18() {
	__ractx._ra57379071Step19()
}
func (__ractx *_ra57379071Ctx) _ra57379071If16() {
	if __ractx._ra57379071Cond17() {
		__ractx._ra57379071Then18()
	}
}
func (__ractx *_ra57379071Ctx) execute() {
	__ractx._ra57379071Step1()
	__ractx._ra57379071Step2()
	__ractx._ra57379071Step3()
	__ractx._ra57379071If4()
	__ractx._ra57379071If8()
	__ractx._ra57379071If12()
	__ractx._ra57379071If16()
}

var _ra57379071Return = &struct{}{}

type _ra57379071Loop struct {
	id        int
	breakLoop bool
}

func _ra57379071RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra57379071RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra57379071Return {
		panic(value)
	}
}
func _ra57379071RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra57379071RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra57379071RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra57379071Loop)
	if !_ra57379071LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra57379071LoopMatches(signal _ra57379071Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
