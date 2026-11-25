package bash

import "fmt"

func (__ractx *_rab0de7f09Ctx) _rab0de7f09Range2() {
	__ractx._rab0de7f09RangeValue3()
	for _, __ractx.v4 = range __ractx.t6 {
		if _rab0de7f09RunLoop(1, func() {
			__ractx._rab0de7f09Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_rab0de7f09Ctx) execute() {
	__ractx._rab0de7f09Step1()
	__ractx._rab0de7f09Range2()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_rab0de7f09Return)
	}
}

var _rab0de7f09Return = &struct{}{}

type _rab0de7f09Loop struct {
	id        int
	breakLoop bool
}

func _rab0de7f09RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab0de7f09RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab0de7f09Return {
		panic(value)
	}
}
func _rab0de7f09RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab0de7f09RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab0de7f09RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab0de7f09Loop)
	if !_rab0de7f09LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab0de7f09LoopMatches(signal _rab0de7f09Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab0de7f09All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab0de7f09Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseUniqFilter(args []string) (stage, error) {
	filter := stage{verb: "uniq"}
	for _, arg := range args {
		switch arg {
		case "-c":
			filter.counted = true
		default:
			return stage{}, fmt.Errorf("uniq flag not supported: %s", arg)
		}
	}
	return filter, nil
}
