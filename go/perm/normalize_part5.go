package perm

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func (__ractx *_ra5b3549cbCtx) _ra5b3549cbCond2() bool {
	return __ractx.v1 == ""
}
func (__ractx *_ra5b3549cbCtx) _ra5b3549cbThen3() {
	{
		__ractx.t2, __ractx.t3 = "", nil
		panic(_ra5b3549cbReturn)
	}
}
func (__ractx *_ra5b3549cbCtx) _ra5b3549cbIf1() {
	if __ractx._ra5b3549cbCond2() {
		__ractx._ra5b3549cbThen3()
	}
}
func (__ractx *_ra5b3549cbCtx) _ra5b3549cbCond5() bool {
	return !utf8.ValidString(__ractx.v1)
}
func (__ractx *_ra5b3549cbCtx) _ra5b3549cbThen6() {
	{
		__ractx.t2, __ractx.t3 = "", fmt.Errorf("invalid scope: %s is not valid UTF-8", __ractx.v0)
		panic(_ra5b3549cbReturn)
	}
}
func (__ractx *_ra5b3549cbCtx) _ra5b3549cbIf4() {
	if __ractx._ra5b3549cbCond5() {
		__ractx._ra5b3549cbThen6()
	}
}
func (__ractx *_ra5b3549cbCtx) _ra5b3549cbCond8() bool {
	return strings.IndexFunc(__ractx.v1, unicode.IsControl) >= 0
}
func (__ractx *_ra5b3549cbCtx) _ra5b3549cbThen9() {
	{
		__ractx.t2, __ractx.t3 = "", fmt.Errorf("invalid scope: %s contains control characters", __ractx.v0)
		panic(_ra5b3549cbReturn)
	}
}
func (__ractx *_ra5b3549cbCtx) _ra5b3549cbIf7() {
	if __ractx._ra5b3549cbCond8() {
		__ractx._ra5b3549cbThen9()
	}
}
func (__ractx *_ra5b3549cbCtx) execute() {
	__ractx._ra5b3549cbIf1()
	__ractx._ra5b3549cbIf4()
	__ractx._ra5b3549cbIf7()
	{
		__ractx.t2, __ractx.t3 = __ractx.v1, nil
		panic(_ra5b3549cbReturn)
	}
}

var _ra5b3549cbReturn = &struct{}{}

type _ra5b3549cbLoop struct {
	id        int
	breakLoop bool
}

func _ra5b3549cbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5b3549cbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5b3549cbReturn {
		panic(value)
	}
}
func _ra5b3549cbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5b3549cbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5b3549cbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5b3549cbLoop)
	if !_ra5b3549cbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5b3549cbLoopMatches(signal _ra5b3549cbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
