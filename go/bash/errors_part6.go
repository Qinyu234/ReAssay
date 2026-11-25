package bash

import "strings"

func (__ractx *_raca379d88Ctx) execute() {
	__ractx._raca379d88If1()
	__ractx._raca379d88Step4()
	{
		__ractx.v5 = *new(strings.Builder)
	}
	__ractx._raca379d88Step5()
	__ractx._raca379d88For6()
	__ractx._raca379d88If44()
	__ractx._raca379d88Step47()
	{
		__ractx.t3 = __ractx.v5.String()
		panic(_raca379d88Return)
	}
}

var _raca379d88Return = &struct{}{}

type _raca379d88Loop struct {
	id        int
	breakLoop bool
}

func _raca379d88RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raca379d88RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raca379d88Return {
		panic(value)
	}
}
func _raca379d88RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raca379d88RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raca379d88RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raca379d88Loop)
	if !_raca379d88LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raca379d88LoopMatches(signal _raca379d88Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raca379d88All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raca379d88Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func hostRootPatterns(root string) (result1 []hostRootPattern) {
	__ractx := &_rad3f0aaf9Ctx{v0: root}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rad3f0aaf9RecoverReturn(value)
	}()
	defer func() {
		_rad3f0aaf9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad3f0aaf9Ctx struct {
	v0     string
	t1     []hostRootPattern
	v2     []string
	v3     string
	v4     map[string]bool
	v5     []hostRootPattern
	v6     func(text string, escaped bool)
	v7     string
	v8     string
	defers []func()
	t10    []string
}
