package auth

import (
	"fmt"
	"strings"
)

func (__ractx *_ra8e99724dCtx) execute() {
	__ractx._ra8e99724dIf1()
	__ractx._ra8e99724dRange4()
	{
		__ractx.t2 = true
		panic(_ra8e99724dReturn)
	}
}

var _ra8e99724dReturn = &struct{}{}

type _ra8e99724dLoop struct {
	id        int
	breakLoop bool
}

func _ra8e99724dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8e99724dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8e99724dReturn {
		panic(value)
	}
}
func _ra8e99724dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8e99724dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8e99724dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8e99724dLoop)
	if !_ra8e99724dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8e99724dLoopMatches(signal _ra8e99724dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8e99724dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8e99724dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
func formatList(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	quoted := make([]string, len(values))
	for i, value := range values {
		quoted[i] = fmt.Sprintf("%q", value)
	}
	return "[" + strings.Join(quoted, " ") + "]"
}
