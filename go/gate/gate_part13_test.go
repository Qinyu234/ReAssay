package gate

import (
	"regexp"
	"sort"
)

func (__ractx *_rac7c17467Ctx) _rac7c17467Step35() {
	sort.Strings(__ractx.v14)
}
func (__ractx *_rac7c17467Ctx) execute() {
	__ractx._rac7c17467Step1()
	__ractx._rac7c17467Step2()
	__ractx._rac7c17467If3()
	__ractx._rac7c17467Step7()
	__ractx._rac7c17467Range8()
	__ractx._rac7c17467Step30()
	__ractx._rac7c17467Range31()
	__ractx._rac7c17467Step35()
	{
		__ractx.t2 = __ractx.v14
		panic(_rac7c17467Return)
	}
}

var _rac7c17467Return = &struct{}{}

type _rac7c17467Loop struct {
	id        int
	breakLoop bool
}

func _rac7c17467RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac7c17467RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac7c17467Return {
		panic(value)
	}
}
func _rac7c17467RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac7c17467RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac7c17467RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac7c17467Loop)
	if !_rac7c17467LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac7c17467LoopMatches(signal _rac7c17467Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac7c17467All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac7c17467Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

var markdownLinkRE = regexp.MustCompile(`\]\(([^)]+)\)`)
