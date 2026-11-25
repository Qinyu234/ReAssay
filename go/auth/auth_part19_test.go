package auth

import "go/ast"

func (__ractx *_rada923635Ctx) _rada923635Cond11() bool {
	return __ractx.v6
}
func (__ractx *_rada923635Ctx) _rada923635IfInit12() {
	__ractx.v5, __ractx.v6 = __ractx.v2.(*ast.Ident)
}
func (__ractx *_rada923635Ctx) _rada923635Then13() {
	{
		__ractx.t1 = __ractx.v5.Name
		panic(_rada923635Return)
	}
}
func (__ractx *_rada923635Ctx) _rada923635If10() {
	__ractx._rada923635IfInit12()
	if __ractx._rada923635Cond11() {
		__ractx._rada923635Then13()
	}
}
func (__ractx *_rada923635Ctx) execute() {
	__ractx._rada923635If1()
	__ractx._rada923635Step4()
	__ractx._rada923635If5()
	__ractx._rada923635If10()
	{
		__ractx.t1 = ""
		panic(_rada923635Return)
	}
}

var _rada923635Return = &struct{}{}

type _rada923635Loop struct {
	id        int
	breakLoop bool
}

func _rada923635RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rada923635RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rada923635Return {
		panic(value)
	}
}
func _rada923635RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rada923635RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rada923635RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rada923635Loop)
	if !_rada923635LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rada923635LoopMatches(signal _rada923635Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rada923635All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rada923635Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
