package desktop

import (
	"bytes"
	"strings"
)

func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Then7() {
	__ractx._ra344d0bd7Step8()
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7If5() {
	if __ractx._ra344d0bd7Cond6() {
		__ractx._ra344d0bd7Then7()
	}
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Cond10() bool {
	return !strings.Contains(__ractx.v4.String(), "http://127.0.0.1:")
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Step12() {
	__ractx.v0.Fatalf("stdout = %q", __ractx.v4.String())
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Then11() {
	__ractx._ra344d0bd7Step12()
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7If9() {
	if __ractx._ra344d0bd7Cond10() {
		__ractx._ra344d0bd7Then11()
	}
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Cond14() bool {
	return __ractx.v5.Len() != 0
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Step16() {
	__ractx.v0.Fatalf("stderr = %q", __ractx.v5.String())
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Then15() {
	__ractx._ra344d0bd7Step16()
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7If13() {
	if __ractx._ra344d0bd7Cond14() {
		__ractx._ra344d0bd7Then15()
	}
}
func (__ractx *_ra344d0bd7Ctx) execute() {
	__ractx._ra344d0bd7Step1()
	__ractx._ra344d0bd7Step2()
	__ractx._ra344d0bd7Step3()
	{
		__ractx.v4 = *new(bytes.Buffer)
	}
	{
		__ractx.v5 = *new(bytes.Buffer)
	}
	__ractx._ra344d0bd7Step4()
	__ractx._ra344d0bd7If5()
	__ractx._ra344d0bd7If9()
	__ractx._ra344d0bd7If13()
}

var _ra344d0bd7Return = &struct{}{}

type _ra344d0bd7Loop struct {
	id        int
	breakLoop bool
}

func _ra344d0bd7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra344d0bd7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra344d0bd7Return {
		panic(value)
	}
}
func _ra344d0bd7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra344d0bd7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra344d0bd7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra344d0bd7Loop)
	if !_ra344d0bd7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra344d0bd7LoopMatches(signal _ra344d0bd7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
