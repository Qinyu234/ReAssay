package world

import "path/filepath"

func (__ractx *_ra9c58f380Ctx) _ra9c58f380Then20() {
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v9
		panic(_ra9c58f380Return)
	}
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380If18() {
	if __ractx._ra9c58f380Cond19() {
		__ractx._ra9c58f380Then20()
	}
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Step21() {
	__ractx.v7 = __ractx.v8
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Then16() {
	__ractx._ra9c58f380Step17()
	__ractx._ra9c58f380If18()
	__ractx._ra9c58f380Step21()
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380If14() {
	if __ractx._ra9c58f380Cond15() {
		__ractx._ra9c58f380Then16()
	}
}
func (__ractx *_ra9c58f380Ctx) execute() {
	__ractx._ra9c58f380If1()
	__ractx._ra9c58f380Step4()
	__ractx._ra9c58f380If5()
	__ractx._ra9c58f380If10()
	__ractx._ra9c58f380Step13()
	__ractx._ra9c58f380If14()
	{
		__ractx.t2, __ractx.t3 = filepath.Join(__ractx.v7, __ractx.v5), nil
		panic(_ra9c58f380Return)
	}
}

var _ra9c58f380Return = &struct{}{}

type _ra9c58f380Loop struct {
	id        int
	breakLoop bool
}

func _ra9c58f380RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9c58f380RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9c58f380Return {
		panic(value)
	}
}
func _ra9c58f380RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9c58f380RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9c58f380RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9c58f380Loop)
	if !_ra9c58f380LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9c58f380LoopMatches(signal _ra9c58f380Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9c58f380All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9c58f380Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
