package bash

import "strings"

func (__ractx *_ra359fea94Ctx) _ra359fea94Loop20() {
	__ractx._ra359fea94Switch21()
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Range18() {
	__ractx._ra359fea94RangeValue19()
	for _, __ractx.v7 = range __ractx.t9 {
		if _ra359fea94RunLoop(1, func() {
			__ractx._ra359fea94Loop20()
		}) {
			return
		}
	}
}
func (__ractx *_ra359fea94Ctx) execute() {
	__ractx._ra359fea94If1()
	__ractx._ra359fea94Step7()
	__ractx._ra359fea94If8()
	__ractx._ra359fea94Step17()
	__ractx._ra359fea94Range18()
	{
		__ractx.t3 = "/" + strings.Join(__ractx.v6, "/")
		panic(_ra359fea94Return)
	}
}

var _ra359fea94Return = &struct{}{}

type _ra359fea94Loop struct {
	id        int
	breakLoop bool
}

func _ra359fea94RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra359fea94RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra359fea94Return {
		panic(value)
	}
}
func _ra359fea94RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra359fea94RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra359fea94RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra359fea94Loop)
	if !_ra359fea94LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra359fea94LoopMatches(signal _ra359fea94Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra359fea94All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra359fea94Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (m Mount) Locate(virtual string) (result1 Layer, result2 string, result3 bool) {
	__ractx := &_ra5f0df52dCtx{v0: m, v1: virtual}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		_ra5f0df52dRecoverReturn(value)
	}()
	defer func() {
		_ra5f0df52dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
