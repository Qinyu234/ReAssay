package filesystem

import "sync"

func (__ractx *_ra7341f1a8Ctx) _ra7341f1a8Step12() {
	__ractx.v6.cond = sync.NewCond(&__ractx.v6.mu)
}
func (__ractx *_ra7341f1a8Ctx) execute() {
	__ractx._ra7341f1a8If1()
	__ractx._ra7341f1a8If4()
	__ractx._ra7341f1a8If7()
	__ractx._ra7341f1a8Step11()
	__ractx._ra7341f1a8Step12()
	{
		__ractx.t3, __ractx.t4 = __ractx.v6, nil
		panic(_ra7341f1a8Return)
	}
}

var _ra7341f1a8Return = &struct{}{}

type _ra7341f1a8Loop struct {
	id        int
	breakLoop bool
}

func _ra7341f1a8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7341f1a8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7341f1a8Return {
		panic(value)
	}
}
func _ra7341f1a8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7341f1a8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7341f1a8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7341f1a8Loop)
	if !_ra7341f1a8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7341f1a8LoopMatches(signal _ra7341f1a8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7341f1a8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7341f1a8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
