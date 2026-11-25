package world

import (
	"strings"
	"unicode"
)

func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecCond14() bool {
	return strings.IndexFunc(__ractx.v0, unicode.IsControl) >= 0
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecThen15() {
	{
		__ractx.t1 = false
		panic(_ra4d5f40ecReturn)
	}
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecIf13() {
	if __ractx._ra4d5f40ecCond14() {
		__ractx._ra4d5f40ecThen15()
	}
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecCond17() bool {
	return strings.HasSuffix(__ractx.v0, ".") || strings.HasSuffix(__ractx.v0, " ")
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecThen18() {
	{
		__ractx.t1 = false
		panic(_ra4d5f40ecReturn)
	}
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecIf16() {
	if __ractx._ra4d5f40ecCond17() {
		__ractx._ra4d5f40ecThen18()
	}
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecCond20() bool {
	return looksLikeShortName(__ractx.v0)
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecThen21() {
	{
		__ractx.t1 = false
		panic(_ra4d5f40ecReturn)
	}
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecIf19() {
	if __ractx._ra4d5f40ecCond20() {
		__ractx._ra4d5f40ecThen21()
	}
}
func (__ractx *_ra4d5f40ecCtx) execute() {
	__ractx._ra4d5f40ecIf1()
	__ractx._ra4d5f40ecIf4()
	__ractx._ra4d5f40ecIf7()
	__ractx._ra4d5f40ecIf10()
	__ractx._ra4d5f40ecIf13()
	__ractx._ra4d5f40ecIf16()
	__ractx._ra4d5f40ecIf19()
	{
		__ractx.t1 = !reservedName(__ractx.v0)
		panic(_ra4d5f40ecReturn)
	}
}

var _ra4d5f40ecReturn = &struct{}{}

type _ra4d5f40ecLoop struct {
	id        int
	breakLoop bool
}

func _ra4d5f40ecRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4d5f40ecRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4d5f40ecReturn {
		panic(value)
	}
}
func _ra4d5f40ecRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4d5f40ecRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4d5f40ecRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4d5f40ecLoop)
	if !_ra4d5f40ecLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4d5f40ecLoopMatches(signal _ra4d5f40ecLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
