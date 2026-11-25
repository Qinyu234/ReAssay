package bash

import "strings"

func _raa4ae47c2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa4ae47c2Loop)
	if !_raa4ae47c2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa4ae47c2LoopMatches(signal _raa4ae47c2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa4ae47c2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa4ae47c2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

type hostRootPattern struct {
	text    string
	escaped bool
}

func replaceHostRoot(text, root, virtual string) (result1 string) {
	__ractx := &_raca379d88Ctx{v0: text, v1: root, v2: virtual}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_raca379d88RecoverReturn(value)
	}()
	defer func() {
		_raca379d88RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raca379d88Ctx struct {
	v0     string
	v1     string
	v2     string
	t3     string
	v4     []hostRootPattern
	v5     strings.Builder
	v6     int
	v7     int
	v8     hostRootPattern
	v9     bool
	v10    int
	v11    string
	defers []func()
}

func (__ractx *_raca379d88Ctx) _raca379d88Cond2() bool {
	return __ractx.v1 == "" || __ractx.v0 == ""
}
func (__ractx *_raca379d88Ctx) _raca379d88Then3() {
	{
		__ractx.t3 = __ractx.v0
		panic(_raca379d88Return)
	}
}
func (__ractx *_raca379d88Ctx) _raca379d88If1() {
	if __ractx._raca379d88Cond2() {
		__ractx._raca379d88Then3()
	}
}
func (__ractx *_raca379d88Ctx) _raca379d88Step4() {
	__ractx.v4 = hostRootPatterns(__ractx.v1)
}
func (__ractx *_raca379d88Ctx) _raca379d88Step5() {
	__ractx.v6 = 0
}
func (__ractx *_raca379d88Ctx) _raca379d88Init7() {
	__ractx.v7 = 0
}
func (__ractx *_raca379d88Ctx) _raca379d88Cond8() bool {
	return __ractx.v7 < len(__ractx.v0)
}
func (__ractx *_raca379d88Ctx) _raca379d88Step10() {
	__ractx.v8, __ractx.v9 = matchHostRoot(__ractx.v0[__ractx.v7:], __ractx.v4)
}
func (__ractx *_raca379d88Ctx) _raca379d88Cond12() bool {
	return !__ractx.v9
}
