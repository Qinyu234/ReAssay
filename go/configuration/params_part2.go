package configuration

import "fmt"

func (__ractx *_raccb27c7fCtx) _raccb27c7fIf13() {
	if __ractx._raccb27c7fCond14() {
		__ractx._raccb27c7fThen15()
	}
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fCase17() bool {
	return _raccb27c7fAny(func() bool {
		return __ractx.t4 == ""
	}, func() bool {
		return __ractx.t4 == "low"
	}, func() bool {
		return __ractx.t4 == "medium"
	}, func() bool {
		return __ractx.t4 == "high"
	})
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fCaseBody18() {
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fSwitchDefault19() {
	{
		__ractx.t2 = &ValidationError{Field: "params.thinking", Reason: fmt.Sprintf("unknown value %q", __ractx.v1.Thinking)}
		panic(_raccb27c7fReturn)
	}
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fCase20() {
	if __ractx._raccb27c7fCase17() {
		__ractx._raccb27c7fCaseBody18()
		return
	} else {
		__ractx._raccb27c7fSwitchDefault19()
	}
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fSwitch16() {
	__ractx.t4 = __ractx.v1.Thinking
	__ractx._raccb27c7fCase20()
}
func (__ractx *_raccb27c7fCtx) execute() {
	__ractx._raccb27c7fIf1()
	__ractx._raccb27c7fIf4()
	__ractx._raccb27c7fIf7()
	__ractx._raccb27c7fIf10()
	__ractx._raccb27c7fIf13()
	__ractx._raccb27c7fSwitch16()
	{
		__ractx.t2 = nil
		panic(_raccb27c7fReturn)
	}
}

var _raccb27c7fReturn = &struct{}{}

type _raccb27c7fLoop struct {
	id        int
	breakLoop bool
}

func _raccb27c7fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raccb27c7fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raccb27c7fReturn {
		panic(value)
	}
}
func _raccb27c7fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raccb27c7fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raccb27c7fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raccb27c7fLoop)
	if !_raccb27c7fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raccb27c7fLoopMatches(signal _raccb27c7fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
